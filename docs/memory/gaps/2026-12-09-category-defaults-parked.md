GAP 2026-12-09 ★2 | repo:bootstrap, tree:macos/tools/mise, cli/,
plan:2026-12-09-mac-adoption-engine | the category defaults and their
scripts/default | parked: with the first category script

**Source** The planning of the Mac adoption on a used Mac, 2026-12-09. The
user ruled "no category script now" and "defer the categories".

The design: `[tools.mise.defaults.categories]` of the `mise` tool (for
example `browsers = "brave-browser"`), and a script `scripts/default` that a
tool runs when it is the default of its category (for example, it sets the
default browser of macOS). The candidates of a category are only the tools
that have `scripts/default`. The first candidate script was the default
browser; macOS has no built-in command for it, and the options were the
`defaultbrowser` Homebrew formula (a new dependency, run
`stackgen-reputation` first and ask the user) or a flag of each browser.
