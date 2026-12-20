#!/usr/bin/env -S uv run --script
# A test script of the library: a git subcommand that writes is refused.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

print(_migrate.git("rev-parse", "--is-inside-work-tree").strip() == "true", file=sys.stderr)
_migrate.git("commit", "--allow-empty", "-m", "x")
_migrate.finish()
