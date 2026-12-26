# Report of U1: the present skills, cut to the customisation

## The result of each source file

| Source file                                                                                                                     | Result                                                                                                                                                                                                                           |
| ------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `repo/tools/node/files/.claude/skills/typescript/SKILL.md.tmpl`                                                                 | Kept lines (all are choices of the owner or ties to bootstrap). Added: the base tsconfig line of `pnpm-workspace`, a pointer `/microsoft/typescript-website`, `/vitest-dev/vitest`. 60 counted lines.                            |
| `repo/tools/node/files/.claude/skills/typescript/references/conventions.md`                                                     | The summary that repeated SKILL.md is cut. Added: the parseArgs CLI rules of `typescript-parseargs-cli`, with a pointer `/nodejs/node`, `/egoist/tsup`. 25 lines.                                                                |
| `repo/tools/pnpm/files/.claude/skills/pnpm/SKILL.md.tmpl`                                                                       | Kept lines. Added: the workspace with no orchestrator of `pnpm-workspace`, and a pointer `/pnpm/pnpm.io`. 24 lines.                                                                                                              |
| `repo/tools/pnpm/files/.claude/skills/pnpm/references/conventions.md`                                                           | Kept lines; the paragraphs that repeated SKILL.md (workspace, audit) are cut. 12 lines.                                                                                                                                          |
| `repo/tools/kotlin/files/.claude/skills/kotlin/SKILL.md.tmpl`                                                                   | Kept lines. Added: the JVM-only scope and the public API tests of `kotlin-library`, and a pointer `/jetbrains/kotlin-web-site`. 34 lines.                                                                                        |
| `repo/tools/kotlin/files/.claude/skills/kotlin/references/conventions.md`                                                       | Kept the bootstrap ties (tool sources, gates); the paragraphs that repeated SKILL.md are cut. 16 lines (was 27, over the limit).                                                                                                 |
| `repo/tools/java/files/.claude/skills/gradle/SKILL.md.tmpl`                                                                     | Kept lines. Added a pointer `/gradle/gradle`. 23 lines.                                                                                                                                                                          |
| `repo/tools/java/files/.claude/skills/gradle/references/conventions.md`                                                         | Kept the wrapper, lockfile and report rules; the paragraphs that repeated SKILL.md are cut. 13 lines.                                                                                                                            |
| `macos/tools/fnox/files/.claude/skills/secrets/SKILL.md.tmpl`                                                                   | Kept lines (each protects a secret or ties to bootstrap). 16 lines.                                                                                                                                                              |
| `macos/tools/fnox/files/.claude/skills/secrets/references/conventions.md`                                                       | Kept lines. Added a pointer `/jdx/fnox`, `/websites/1password_dev_cli`. 18 lines.                                                                                                                                                |
| `macos/tools/mise/files/.claude/skills/mac-setup/SKILL.md.tmpl`                                                                 | Kept lines. 17 lines.                                                                                                                                                                                                            |
| `macos/tools/mise/files/.claude/skills/mac-setup/references/conventions.md`                                                     | Kept lines. Added a pointer `/websites/mise_jdx_dev`, <https://docs.brew.sh>. 19 lines.                                                                                                                                          |
| `macos/tools/git/files/.claude/skills/git-identity/SKILL.md.tmpl`                                                               | Kept lines. 22 lines.                                                                                                                                                                                                            |
| `macos/tools/git/files/.claude/skills/git-identity/references/conventions.md`                                                   | Kept lines. Added a pointer `/git/htmldocs`. 24 lines.                                                                                                                                                                           |
| The `references/local.md` seeds of the seven skills                                                                             | Kept, unchanged.                                                                                                                                                                                                                 |
| `[contributes.*.skill.lines]` of 1password-cli, age, 1password, bitwarden, ssh, gh, glab, homebrew, mas, setapp, macos-defaults | Kept lines: each protects a secret or names a bootstrap key or task.                                                                                                                                                             |
| `bundles/kotlin-library.md` (stackgen-v9.0.0)                                                                                   | To the `kotlin` skill: the JVM-only scope, the tests through the public API. The rest was already there or is a pointer.                                                                                                         |
| `bundles/pnpm-workspace.md`                                                                                                     | To the `pnpm` skill: members by name, `pnpm --filter "<name>..." run build`. To `typescript`: `ESNext`, `moduleResolution: bundler`, `verbatimModuleSyntax`. The gates, mise and secrets text is bootstrap's own and is dropped. |
| `bundles/typescript-parseargs-cli.md`                                                                                           | To `typescript/references/conventions.md`: the parseArgs CLI rules. The vwf text (flows, design system) is dropped.                                                                                                              |

NO SKILL: none. Each of the eight skills stays.

## Candidates from the generated skills (linter, backend, devops)

The generator wrote extra reference files in the `typescript` and `pnpm`
skills of `linter`, `95octane/backend` and `95octane/devops`. Nothing is
copied. The user decides on each line below.

- CANDIDATE: typescript: three import groups (external, `@/`, `import type`), a
  blank line between, sorted.
- CANDIDATE: typescript: a boolean name starts with an auxiliary verb
  (`isLoading`, `hasError`).
- CANDIDATE: typescript: a module name is singular (`user`, `ride`).
- CANDIDATE: typescript: the `build` script runs `clean`, `check`, `build:ts`,
  `build:alias` in this order.
- CANDIDATE: typescript: `vite-tsconfig-paths` resolves `@/` in Vitest;
  `tsc-alias` and it are dev dependencies of each package with `@/`.
- CANDIDATE: typescript: `src/_testUtils/global.ts` is `globalSetup`, `setup.ts`
  is `setupFiles`; coverage excludes `src/_testUtils/**`.
- CANDIDATE: typescript: `testTimeout: 30000`.
- CANDIDATE: typescript: test data comes from `@faker-js/faker`.
- CANDIDATE: typescript: log the response in `afterEach` and `onTestFailed`.
- CANDIDATE: typescript: per-module test scripts (`test:users`); a test script
  with backing services runs `wait-on` and the secrets runner first.
- CANDIDATE: typescript: start telemetry in its own entry module, before any
  other import.
- CANDIDATE: typescript: put the trace id in the logger once, at setup; flush
  telemetry on shutdown with a bounded timeout.
- CANDIDATE: typescript: a timeout on each outbound call; pass a cancellation
  signal down.
- CANDIDATE: typescript: keep config and secrets apart; a secret is never
  logged.
- CANDIDATE: pnpm: `.npmrc` has `fund=false` and `ignore-scripts=true`.
- CANDIDATE: pnpm: `minimumReleaseAgeExclude` holds only the own scope and
  low-risk pins.
- CANDIDATE: pnpm: `allowBuilds` is the one build allowlist; pnpm 11 ignores
  `onlyBuiltDependencies` and the other old keys without a warning, so delete
  them.
- CANDIDATE: pnpm: `injectWorkspacePackages: true`, `linkWorkspacePackages:
  deep`, `managePackageManagerVersions: true`.
- CANDIDATE: pnpm: `requiredScripts` (`clean`, `build`) in a monorepo.
- CANDIDATE: pnpm: `peerDependencyRules`: prefer `allowedVersions`, then
  `ignoreMissing`, `allowAny` last.
- CANDIDATE: pnpm: a published package has `files` (`./dist/`, `package.json`)
  and one `exports` subpath for each barrel.
- CANDIDATE: pnpm: a major range for a stable package, a minor range for `0.x`,
  unstable or one-version families.
- CANDIDATE: pnpm: commit a lockfile change apart, as `ops: update pnpm
  lockfile`.
