# U1 — The check script of the mise tool

- **Read first:** `repo/tools/python/scripts/check`,
  `repo/tools/fnox/scripts/check`, `repo/tools/mise/scripts/derive`,
  `e2e/repo/config/config_test.go`.
- **Lazy-load:** `e2e/internal/repocase/`, `cli/internal/scripts/scripts.go`.

## Ruling

> D1: User, 2026-12-15: 'Also env, settings'. In each mise.<env>.toml of
> .config/mise/conf.d/zz-repo/, the rule examines [tools], [env] and
> [settings]. A leaf of [env] or [settings] is refused when a selected tool
> ships a leaf with the same path. The keys below `env._` (for example
> `_.path`) stay permitted, and so does the setting
> minimum_release_age_excludes, because mise adds the items of all files
> together, so the key replaces nothing (tested 2026-12-15). mise does not do
> so for disable_tools, so that key is refused. A setting below pypi is
> compared as the one below pipx, because mise reads both names (tested);
> another second name that mise can have is a limit that the docs name. [env]
> is compared by the name of the variable, as a string, as a table
> (GOTOOLCHAIN = { value = ... }) or in [[env]], because mise sets the
> variable for each form (tested). [shell_alias], [tasks] and each other table
> stay permitted. mise.local.toml and mise.<env>.local.toml are not examined:
> .gitignore ignores them, so they are personal. mise reads no other file name
> there (tested).

> D2: User, 2026-12-15: 'Refuse it too'. A [tools] entry is refused when any
> tool of the catalog has that mise tool and covers the environment of the
> file (D6), selected or not, within the limits of D12. A tool that the
> catalog does not have stays permitted, with no message. Consequence,
> approved at the gate: a new catalog tool can stop the next sync of a
> repository that pins it in zz-repo, so each new mise tool of the catalog
> gets an item in docs/sync/migrate.md.

> D3: User, 2026-12-15: 'By hand, with M76'. bootstrap migrate moves nothing.
> The new item of docs/sync/migrate.md is M76, or the next free number when
> M76 is in use; the error lines name the same number. virajp/linter
> (npm.package_manager) and virajp/docker-images (apko, cosign, crane,
> melange) follow it in their own repositories, not in this plan.

> D4: Approved at the gate: in a new check script of the mise tool,
> repo/tools/mise/scripts/check, as the Python floor is in the check script of
> python. The engine does not change. The sync and bootstrap check run the
> script from the clone, before a write. The rule is for the repo side only:
> zz-macos does not change, and so do the other mise files of the repository.

> D5: Stated: both names are compared in one form: without [options] at the
> end (D12 examines them) and without core:, with pypi: as pipx:, with nodejs
> as node and golang as go (mise ls gives node and go for them, tested), and
> two names are the same tool when they share a backend of the mise registry,
> where a name that is a backend stands for itself. Thus aqua:jqlang/jq is jq,
> github-cli is gh, firebase is npm:firebase-tools, and npm:pnpm is pnpm.
> 'mise registry --json' gives short and backends from the binary, in 0.03 s.
> When that command fails, the script compares without the backends.

> D6: Stated, changed by D12: an entry of [mise.tools] covers the environments
> of its envs (the default is main_env), and an entry of
> [mise_env.<env>.tools] covers <env>; with requires_found, only when one of
> the names exists, by the search rule of docs/design/repo.md
> (requires_found). The [env] and [settings] tables of [mise] cover each
> environment that an entry of [mise.tools] of that tools.toml covers, without
> its requires_found, or the default_envs when it has no such entry; those of
> [mise_env.<env>] cover <env>. Only an environment in environments of
> repo.toml counts (.data.repo.environments of describe; when the key is
> absent, it is the list with only main_env of repo/tools/mise/tools.toml, as
> in the sync). mise.<env>.toml is compared with <env>. The file mise.toml of
> zz-repo is not examined: the mise.<env>.toml files of bootstrap and
> .config/mise.toml win over it, so its keys replace no value of bootstrap
> (tested). When the env list of a selected tool leaves out a covered
> environment, the key is still refused, because the user can add it there.

> D7: Stated: it reads the catalog from its own clone first, and stops with 0
> when no key matches. Only for a match does it run 'bootstrap describe
> --json' (BOOTSTRAP_BIN, else mise x -- bootstrap) with BOOTSTRAP_CLONE set
> to the clone of the script, and reads .data.tools[].name, which has the
> dependencies and the required members too. Tested with 6.9.0: a sync that
> fetches its own clone does not wait for a lock. When describe fails, the
> script stops as the check script of python does: code 1 stays 1, any other
> code prints one line and gives 2.

> D8: Stated: one line on stdout for each refused key of a file, then exit 2.
> Selected tool: '[<table>] <key> in <file>: the bootstrap tool <tool> ships
> it - remove it, and set the value in [<override>] of
> .config/bootstrap/tools.toml (M76 of docs/sync/migrate.md)'. <override> is
> overrides.mise_env.<env>.<table>, with the environment of the file. An
> environment override also works for a key of [mise.*] (tested). For a tool,
> the table is tools.<name> with the shipped name, quoted when TOML needs it,
> not the name of the file, and the line ends the table with the key version.
> For an [env] value that bootstrap ships as a table, for example
> CLOUDSDK_PYTHON, the table is env.<name>, with the key value. When two
> selected tools ship the key, the one line names each, with ', ' between
> them. Tool not selected: '[tools] <key> in <file>: bootstrap has it in the
> tool <tool> - remove it, then run bootstrap add tool <tool> (M76 of
> docs/sync/migrate.md)'. The removal comes first, because add also runs the
> check. A value of the file is never in a line. A file that is not valid TOML
> gives 'cannot read <file>' and exit 2. For a file of the active environment,
> mise fails before the script starts, and its own error stops the sync; this
> is accepted.

> D9: Approved at the gate, changed by D12: an override cannot add a key, and
> cannot change the envs or the requires_found of a mise tool. Such a value is
> permitted in zz-repo (D12). M76 names env of [tools.<tool>] as the fix when
> the env list of a selected tool leaves out an environment that the catalog
> entry covers.

> D11: User, 2026-12-15: 'Refuse them too', then 'Approve' for an override of
> them. repo/tools/mise/tools.toml gets a [mise.settings] table with
> activate_aggressive, all_compile, env_shell_expand, gpg_verify, lockfile and
> minimum_release_age, with the values of .config/mise.toml. The sync then
> writes them in conf.d/mise/mise.<env>.toml too, which wins over
> .config/mise.toml. Thus [overrides.mise.settings] and
> [overrides.mise_env.<env>.settings] change them, and the rule and the line
> of D8 apply to them as to each other shipped key. Tested in a scratch clone
> with 6.9.0 and no engine change: each of the six for all environments,
> gpg_verify for ci only, and the defaults do not change. .config/mise.toml
> keeps its values as the base for a run with no MISE_ENV, where no override
> applies; this is accepted, because no file of zz-repo wins over it there
> today (tested). A comment at each of the two places names the other, because
> the values must agree. [env] REPO_NAME and MEMBERS are refused in each
> mise.<env>.toml, with the line '[env] <key> in <file>: bootstrap sets it
> from <source> of .config/bootstrap/repo.toml - remove it, and change
> <source> (M76 of docs/sync/migrate.md)', where <source> is repo_name or
> [members.*].

> D12: User, 2026-12-15: 'all settings that we are blocking / rejecting, must
> be overridable by user, otherwise this will block user from adopting
> bootstrap', then 'Approve' for this rule: bootstrap refuses a key only when
> the user can set the same value in .config/bootstrap/. Each other key stays
> permitted in zz-repo, with no message. Permitted are thus: (a) a pin or a
> key in an environment that the catalog entry does not cover (D6); (b) a tool
> entry that no override can express: a list of versions, or a table or a name
> with [options] that has an option that the shipped entry does not have, for
> example postinstall; (c) an [env] table with a key other than value that the
> shipped value does not have, for example tools = true over a string; a table
> with only value is the same as a string, so it is refused; (d) a pin of a
> tool that is the alternative of a selected tool, for example aube with pnpm
> selected: the catalog folder of the one has scripts/migrate-<the other>, and
> the two cannot be selected together. A pin of (b) also sets its own version
> with no check; this limit is accepted and the docs name it. Tested with
> 6.9.0: an override works for 86 of the 87 shipped [tools], [env] and
> [settings] keys, and cargo:cargo-edit was not written because the test had
> no Cargo.toml. One value stays blocked on purpose: a Python below 3.11, by
> the check script of python.

## Edits

1. **`repo/tools/mise/scripts/check`** (new, mode 755, bash, with a header
   comment as the script of python): the rule. Start from the prototype below,
   which ran on seven repositories. Correct these points of it:
   - Put the full filter in parentheses before `| .file = …`: without them, only
     the last part gets the file, and the lines print `null`.
   - Write the lines of D8, also for a file that is not valid TOML. A failure of
     `yq` in a loop or a substitution must not pass silently.
   - Handle a failure of `describe` as D7 says.
   - Sort the lines by file and key, so the output is stable.
   - Examine only the file names of D1, and read `[[env]]` and the table form of
     a
     variable.
   - Compare the tools as D5 says: by any shared backend, also for two short
     names.
   - Permit each case of D12, and compute the covered environments as D6 says.
     The
     prototype has neither.
   - Add `REPO_NAME` and `MEMBERS` (D11).
   - Find the place of the shipped key and its shipped name, and join the tools
     and
     the places in one line (D8). The prototype prints one line for each tool.
2. **`repo/tools/mise/tools.toml`**: the table `[mise.settings]` of D11, with
   its
   comment. **`files/.config/mise.toml.tmpl`**: only the comment of D11.
3. **`e2e/repo/config/zzrepo_test.go`** (new): `TestZzRepo`, with these cases.
   Each
   refused case expects code 2, the full line, and no written file.
   - a pin of a selected tool in `mise.dev.toml`, and the same as `core:node`,
     `nodejs` and with `[options]`;
   - a pin by a backend name of the registry, for example `aqua:jqlang/jq`;
   - a pin of a catalog tool that is not selected; a pin of a dependency or of a
     required member, which counts as selected;
   - a `[settings]` key as a dotted key and as a table; an `[env]` key;
   - a `[mise_env.ci]` key in `mise.ci.toml` (refused) and in `mise.dev.toml`
     (permitted), for example `disable_tools`;
   - permitted: `minimum_release_age_excludes`, a pin and a setting in
     `zz-repo/mise.toml`, `aube`
     with `pnpm` selected, `_.path`, an own `[env]` and `[settings]` key, a key
     of a tool
     that is not selected, a tool that the catalog does not have, a
     `[shell_alias]`, an empty file, the seeds, and no `zz-repo` folder;
   - the override place: a tool only in `[mise_env.dev.tools]`, for example
     `npm:typescript-language-server`; `settings.os` in `mise.ci.toml` with
     `swift` (one line, two
     tools); `CLOUDSDK_PYTHON` as a string
     (the key `value`);
   - `gpg_verify` and `REPO_NAME`, which are in the shipped `.config/mise.toml`
     (the line of D11);
   - the six settings of D11 in `[mise.settings]` equal those of the template;
   - `gpg_verify` with an override for `ci` only;
   - for each refused key of these cases, the override that the line names: the
     sync
     then passes and writes the value (D12);
   - permitted: a dev tool and an `[env]` key of a dev tool in `mise.ci.toml`,
     `ruff`
     with no `pyproject.toml`, `postinstall` of `node` as a table and as
     `node[postinstall=x]`, a list of versions, and `tools = true` over a
     string;
   - `pypi:pyrefly` for `pipx:pyrefly`, and `pypi.uvx` for `pipx.uvx`;
   - `github-cli` for `gh`, and `firebase` for
     `npm:firebase-tools`;
   - `settings.os` in `mise.ci.toml` with `environments = [ "dev" ]`
     (permitted),
     and in `mise.dev.toml` with no `environments` key (refused);
   - `GOTOOLCHAIN` as a string, as a table with only `value` and in `[[env]]`
     (each refused), and
     `CLOUDSDK_PYTHON` as a string;
   - `mise.local.toml` in `zz-repo` (permitted);
   - a `mise.ci.toml` that is not valid TOML, in a run with the environment
     `dev`,
     because the mise shim of the tests hides the error of mise itself; a
     `describe` that fails;
   - `bootstrap check` with a refused key: code 2.

The prototype:

```bash
#!/usr/bin/env bash
set -euo pipefail
cat > /dev/null
shopt -s nullglob
own=(.config/mise/conf.d/zz-repo/*.toml)
((${#own[@]})) || exit 0
tool_() {
  local n=$1
  shift
  if command -v "$n" > /dev/null 2>&1; then "$n" "$@"; else mise x "$n@latest" -- "$n" "$@"; fi
}
tools=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
bin=(mise x -- bootstrap)
[[ -z ${BOOTSTRAP_BIN:-} ]] || bin=("$BOOTSTRAP_BIN")
catalog=$(for f in "$tools"/*/tools.toml; do
  t=${f%/tools.toml}
  t=${t##*/} tool_ yq -p toml -o json -I0 '{"tool": strenv(t), "mise": .mise, "mise_env": .mise_env}' "$f"
done | tool_ jq -cs .)
names=$(mise registry --json 2> /dev/null) || names='[]'
# shellcheck disable=SC2016
filter='
def leaves: . as $d | [paths | select(all(.[]; type=="string")) | . as $p | select($d|getpath($p)|(type!="object" and type!="null"))];
def canon($r): sub("\\[.*\\]$";"") as $n | ($n|sub("^core:";"")) as $n | {nodejs:"node",golang:"go"}[$n] // ([$r[]|select(.backends|index([$n]))|.short][0]) // $n;
. as $o | $cat[0] as $c | $reg[0] as $r
| (($o.tools//{}|keys[]) as $k | $c[] | .tool as $t | select([(.mise.tools//{}|keys[]), (.mise_env//{}|.[]|.tools//{}|keys[])]|map(canon($r))|index($k|canon($r))) | {kind:"tools", key:$k, tool:$t}),
  ({env:($o.env//{}),settings:($o.settings//{})}|leaves[]|select(.[0:2]!=["env","_"])) as $p
  | $c[] | .tool as $t | select([.mise, (.mise_env//{}|if $env=="" then .[] else .[$env]//{} end)]|map({env,settings}|leaves[])|index([$p])) | {kind:$p[0], key:($p[1:]|join(".")), tool:$t}'
rows=$(for f in "${own[@]}"; do
  env=${f##*/mise}
  env=${env%.toml}
  env=${env#.}
  tool_ yq -p toml -o json '. // {}' "$f" | tool_ jq -c --arg env "$env" --arg file "$f" --slurpfile cat <(printf '%s' "$catalog") --slurpfile reg <(printf '%s' "$names") "$filter"' | .file=$file | .env=$env'
done)
[[ -n $rows ]] || exit 0
sel=$(BOOTSTRAP_CLONE=${tools%/repo/tools} "${bin[@]}" describe --json)
out=$(tool_ jq -r --argjson s "$sel" '. as $x | ([$s.data.tools[]|select(.name==$x.tool)][0]) as $t
 | if $t then "\(.file): [\(.kind)] \(.key) SELECTED \(.tool)" elif .kind=="tools" then "\(.file): [tools] \(.key) ADD \(.tool)" else empty end' <<< "$rows")
[[ -z $out ]] || {
  printf '%s\n' "$out"
  exit 2
}
```

## Verification

- `mise x -- go test ./e2e/repo/config/ -run TestZzRepo`.
- `mise x -- mise run code:format --all` and `mise x -- mise run code:lint
  --all`
  pass, with ShellCheck.

## Guardrails

- Do not change `cli/`, another `tools.toml` or the `zz-repo` seeds.
- Do not print a value of a file: an `[env]` value can be a secret.

## Commit

`feat: refuse a zz-repo key that bootstrap ships`
