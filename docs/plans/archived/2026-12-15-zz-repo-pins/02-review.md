# U2 — Review: the check script

## Scope

> D10: Stated: teams, model opus, one review unit U2, because the plan lands a
> script that each consumer runs in each sync. The plan requires
> 2026-12-15-code-check-group: both change docs/sync/, docs/design/mise.md and
> CLAUDE.md, and M76 follows its M75.

This review covers U1: the branch delta since the branch base. Pay attention to
these points:

- No value of a `zz-repo` file reaches an output line or an error of a tool.
- A key or a file name with a quote, a space or a tab cannot break the rows.
- A failure of `yq`, `jq`, `mise` or `describe` never gives exit 0 with no line.
- The override that a line names always works (D12).
- A permitted key is never refused: a false refusal stops each sync of a
  repository.
- The script writes nothing, and it runs with the bash 3.2 of macOS.
- A test that can pass for the wrong reason.
