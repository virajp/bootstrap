# U1 — The category skills and its six tools

- **Read first:** `repo/categories.toml`,
  `repo/tools/_security_base/tools.toml`,
  `repo/tools/pulumi/tools.toml`, `docs/design/tools.md` ("The keys of a tool",
  "The `[defaults]`, `[questions]` and `[contributes]` tables").

## Ruling

> D7: The user ruled the category: "We can add a new category called `skills`
> (visible in TUI) where we can add tools which are only skill."
> [category.skills] has the title Skills and is the last one. The tools are
> postgres, oidc, otel-lgtm, temporal, container-image and audit-store: each has
> only a tools.toml with category, default_envs = ["dev"], depends = [],
> description, root_only = false and summary, with no install, no task and no
> detect script. audit-store has the question datastore with the choices d1 and
> postgres. Their skills come in plan 3, after the review of the samples, so the
> description says that the tool gives rules, not an install.

## Edits

0. **Precondition.** Read `cli/VERSION`. It must be newer than `7.0.1`, and
   `git tag --list 'bootstrap@*'` must have a tag that contains the commits of
   `2026-12-23-pack-values-engine`. If not, change nothing and return a gap: the
   user must release the engine first.
1. **`repo/categories.toml`** — add `[category.skills]`.
2. **`repo/tools/{postgres,oidc,otel-lgtm,temporal,container-image,audit-store}/tools.toml`**
   — the six tools of D7.

## Verification

- `mise x -- go test ./internal/source/` in `cli/` is green
  (`TestEngineNamesNoTool` reads the new folder names).
- `BOOTSTRAP_CLONE=$PWD mise x -- bootstrap catalog --json` shows the six tools
  in
  the category `skills`.
- `mise x -- mise run code:format --all` is green.

## Commit

`feat: add the category skills with six tools`
