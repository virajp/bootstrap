# Report of U6: fnox, github and pulumi

The sources are at `stackgen-v9.0.0`, below `plugins/stackgen/stacks/`.

## The source files and their result

### fnox (skill `fnox` of the repo tool `fnox`)

| Source                                          | Result                                                                                                                                                                                                                       |
| ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bundles/fnox.md`                               | kept lines: fnox for development only, CI from the forge, deploy from the cloud store; the injection around the task. The rest repeats the pack or is bootstrap's own (the seed, the check task).                            |
| `capability-provider/fnox/conventions.md`       | kept lines: no value and no cipher text in the config, keychain as default, mise env for a value that is not secret, the names `<REPO>_<KEY>` and `GLB_<KEY>`, `fnox.local.toml`. Dropped: "Moving from the encrypted mode". |
| `capability-provider/fnox/pack.yaml`            | no text to keep (metadata only).                                                                                                                                                                                             |
| `capability-provider/fnox/skills/fnox/SKILL.md` | kept lines: the two rules (wrap the task, no value in the config). A pointer replaces the rest.                                                                                                                              |
| `.../references/access-shape.md`                | kept lines: the boundary is outside the process, tests read the environment, names and issuers only. The credential behaviour of a cloud store: a pointer.                                                                   |
| `.../references/contract-satisfaction.md`       | kept lines: onboarding and offboarding, `fnox list` without `-V`, `fnox get` prints the value. The `fnox activate` text is replaced by the tie to `env = "exec"` of the seed.                                                |
| `.../references/cost-shape.md`                  | kept lines: each `exec` reads a cloud store again, so wrap only the outermost task. The pricing text: a pointer.                                                                                                             |
| `.../references/local-stack.md`                 | kept lines: a test never calls fnox; CI runs the same task. The rest (no service, no port) gives no rule.                                                                                                                    |
| `.../references/pick-and-trade.md`              | kept lines: a cloud store only for a secret that the team shares, rotates centrally or audits. The comparison with hosted managers: a pointer.                                                                               |

The skill names no rule of the Mac skill `secrets` (the global config, `op`,
the `brew` profile, the chat rules).

### github (skill `github-actions` of the repo tool `github`)

| Source                                    | Result                                                                                                                                                                                                                                                                                                                                                            |
| ----------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bundles/github-actions.md`               | kept lines: one CI system for each repository. The text about the `cicd` axis of stackgen is dropped.                                                                                                                                                                                                                                                             |
| `ci-system/github-actions/conventions.md` | kept lines: mise is the one setup step, `mise run <task>` steps, `MISE_ENV: ci`, pins, OIDC. The tag grammar `<project>-<env>-v<semver>` is replaced by the tie to `release:<project>:<kind>`.                                                                                                                                                                    |
| `ci-system/github-actions/pack.yaml`      | no text to keep (metadata only).                                                                                                                                                                                                                                                                                                                                  |
| `.../skills/github-actions/SKILL.md`      | kept lines: one pipeline; mise and nothing else.                                                                                                                                                                                                                                                                                                                  |
| `.../references/layout.md`                | kept lines: the CI system is a recorded fact (ask), do not overwrite a workflow, root `.github/workflows/`, one file for each concern, the three monorepo shapes as a choice of the user, the shared-package trap.                                                                                                                                                |
| `.../references/toolchain.md`             | kept lines: no setup action and no runner-image tool, `mise install` before the first task, `bootstrap add tool`, never `mise use`. The claim `task.run_auto_install = false` is dropped: no bootstrap config sets it.                                                                                                                                            |
| `.../references/gates.md`                 | kept lines: the triggers, the cheap-first order, no cancel of parallel jobs, the cancel rule of pull requests and of the default branch. The `wait-on` text: dropped (the harness contract of vwf owns it).                                                                                                                                                       |
| `.../references/credentials.md`           | kept lines: OIDC, explicit minimal `permissions`, no secret in a log, no field of a pull request in a script. Environments as the approval gate moved to the release paragraph.                                                                                                                                                                                   |
| `.../references/pinning-caching.md`       | kept lines: SHA pins with a version comment (tied to `code:lint:07-pinact`, `setup:deps:70-pinact` and `min_age`), pin upgrades in their own change, cache only downloads keyed on the lockfile. The rest: a pointer.                                                                                                                                             |
| `.../references/release.md`               | kept lines: own file, a tag starts it, the tag check and the branch check with a full checkout, the gates again, concurrency by tag with no cancel, skip a published version, an environment. The Actions traps (`uses` takes no expression, a dispatch for a trusted publisher, a tag pushed with `GITHUB_TOKEN`): a pointer, because the GitHub docs give them. |

### pulumi (skill `pulumi` of the repo tool `pulumi`)

| Source                         | Result                                                                                                                                                                                                                                                                                                                                                                                                                |
| ------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bundles/typescript-pulumi.md` | kept lines: own repository for the infrastructure, no Effect (the model of Pulumi only), no resource in `apply`, one stack for each environment, the layout, the typed config at the top, no plain-text secret, credentials from the environment, the mock tests, `preview` in CI, the blast radius and the stop before an apply that is not reversible. The `iac` coverage exemption of vwf is dropped: vwf owns it. |

## Candidates from the local skills

The local skills of linter, backend and devops are a second source. U6 copied
nothing from them. The user decides each line below.

- CANDIDATE: github-actions: The mise config has no lock, so `mise install` in
  CI needs no `--locked` (linter `references/toolchain.md`).
- CANDIDATE: pulumi: One program for all stacks, with a `Pulumi.<stack>.yaml`
  for each environment and no entry file for each environment (devops
  `references/program.md`); it differs from the bundle layout
  `src/stacks/<environment>.ts`.
- CANDIDATE: pulumi: Layout `src/functions/` for the factory of one cloud
  concept and `src/modules/` for each `ComponentResource`, with `parent: this`
  and `registerOutputs` (devops `references/program.md`).
- CANDIDATE: pulumi: Each resource option (`deleteBeforeReplace`,
  `retainOnDelete`, `ignoreChanges`, `protect`, `dependsOn`) gets a comment that
  says why; `protect` only on a resource that cannot be made again (devops
  `references/program.md`).
- CANDIDATE: pulumi: One explicit cloud provider at the composition root, given
  to the modules through `opts` (devops `references/program.md`).
- CANDIDATE: pulumi: The stack outputs are one typed object, narrow; a secret
  Output is never changed to a plain string (devops `references/program.md`).
- CANDIDATE: pulumi: Do not branch on the stack name in code; read the
  difference from the stack config (devops `references/stacks-config.md`).
- CANDIDATE: pulumi: The secret inputs of a stack come from the fnox profile of
  the stack (`fnox -P <stack> exec`), read with a `requireEnvSecret` helper; a
  stack file has no `secure:` value (devops `references/stacks-config.md`).
- CANDIDATE: pulumi: Run Pulumi only through the tasks
  `p:<project>:<preview|up|refresh|destroy>`, never `pulumi up` in a shell
  (devops `references/stacks-config.md`).
- CANDIDATE: pulumi: `Pulumi.yaml` sets `packagemanager: pnpm`; an ESM program
  adds no `nodeargs` loader line (devops `references/stacks-config.md`).
- CANDIDATE: pulumi: Import a resource made by hand before the program declares
  it (devops `references/stacks-config.md`).
- CANDIDATE: pulumi: Tests in `test/<function>.test.ts`, with the mocks set
  before a dynamic import of the module (devops `references/testing.md`).

The fnox skills of 95octane, backend and devops describe the retired encrypted
mode (age, a ciphertext guard), so they give no candidate.

## NO SKILL

none: each of the three items has customisation.
