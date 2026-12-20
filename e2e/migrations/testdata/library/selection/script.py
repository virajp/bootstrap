#!/usr/bin/env -S uv run --script
# A test script of the library: selection reads the selected tools and their install keys.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

sel = _migrate.selection()
lines = []
for name, t in sorted(sel.items()):
  lines.append(name + " " + " ".join(t["install"]) + " " + str(sorted(t["install_env"].items())))
_migrate.write_text("selection.txt", "\n".join(lines) + "\n")
_migrate.finish()
