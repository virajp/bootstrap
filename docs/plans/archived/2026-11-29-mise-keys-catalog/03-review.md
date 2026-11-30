# U3 — Review: the declared keys and the engine without fallbacks

## Scope

U1 and U2, the catalog declarations and the engine change: the branch delta
since the branch base. D11: the folder changes runnable Go code of the engine
and the catalog that it reads, so this review runs `/code-review` and
`/security-review` and the two reviewers. Pay attention to: the declared
values equal the fallbacks of the engine half (K1); no Go file of
`cli/internal/` keeps a fixed env name, mise command or own folder outside
tests and the items of D5 (D14); the catalog-folder behaviour of D7 for a
missing key; the check with no `BOOTSTRAP_CLONE` (D9).
