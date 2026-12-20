#!/usr/bin/env -S uv run --script
# A test script of the library: a .git part below the root (a member or a nested repository) is refused.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

_migrate.write_text("member/.git/hooks/post-checkout", "x\n")
_migrate.finish()
