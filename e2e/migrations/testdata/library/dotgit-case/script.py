#!/usr/bin/env -S uv run --script
# A test script of the library: a .git part in another case is refused, as a file system that ignores case reads it.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text("member/.Git/config", "x\n")
_migrate.finish()
