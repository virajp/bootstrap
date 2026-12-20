#!/usr/bin/env -S uv run --script
# A test script of the library: values() names a file of a values folder outside HOME with no link, and an item shows its absolute path.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.toml_set(_migrate.values("macos.toml"), "format", 3)
_migrate.write_text(_migrate.values("notes/a.txt"), "a\n")
_migrate.item("L10-values", _migrate.values("macos.toml"), "Which value?", key="x")
_migrate.finish()
