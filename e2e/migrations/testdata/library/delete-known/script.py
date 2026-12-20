#!/usr/bin/env -S uv run --script
# A test script of the library: delete_known deletes a file whose sha256 is in the list, else it prints an item.

import os
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.join(os.environ["BOOTSTRAP_CLONE"], "repo", "migrations"))
import _migrate  # noqa: E402

KNOWN = [
  "75a213fccc3af9043e310577f46e8f7861d214db7f0477deb7898717aae9328b",
  "B598C19A7C0DA5BA9F88EC4A0905B85D084680F8581BD92F51DF3E7A46727525",
]

_migrate.delete_known("known.txt", KNOWN, "L11-known", "q")
_migrate.delete_known("upper.txt", KNOWN, "L11-known", "q")
_migrate.delete_known("changed.txt", KNOWN, "L12-changed", "changed.txt differs from each known copy: delete it?")
_migrate.delete_known("folder", KNOWN, "L13-folder", "folder is a folder: delete it?")
_migrate.delete_known("missing.txt", KNOWN, "L11-known", "q")
_migrate.delete_known("changed.txt", [], "L14-kept", "q")
_migrate.finish()
