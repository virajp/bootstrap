GAP 2026-12-09 ★2 | repo:bootstrap, tree:cli/internal/tui,
plan:2026-12-09-mac-adoption-engine | a TUI screen that shows and changes the
feature picks | parked: after the Mac adoption plans land and the user tests
them on the Mac

**Source** The planning of the Mac adoption on a used Mac, 2026-12-09. The
user said: "Let's first build this and test it out then work on TUI".

The engine folder adds the picks `[tools.mise.defaults.features]` with the
rule `[choices] <key> = { from = "<path>" }`. Only `bootstrap mac detect
--add` asks for a pick. `bootstrap mac tui` needs a screen that lists each
feature, its candidates and the pick, and lets the user change it. Design it
in the artifact `QGqhhDrKesC3N2Kz7x1nr5` first.
