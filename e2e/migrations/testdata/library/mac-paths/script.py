#!/usr/bin/env -S uv run --script
# PATHS .config/app
# A test script of the library: a Mac path of a # PATHS line and a path of the values folder are usable.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text(".config/app/a.conf", "new\n")
_migrate.toml_set(".config/bootstrap/macos.toml", "format", 3)
_migrate.finish()
