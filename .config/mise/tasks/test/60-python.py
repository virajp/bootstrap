#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.11"
# dependencies = []
# ///
# MISE description="Run the e2e task packages on Python 3.11 and on the newest Python minor version"
# MISE tools={uv="latest", gotestsum="latest", gomplate="latest"}
# USAGE flag "--all" help="run each test again, also a test whose inputs did not change (go test -count=1)"

# Runs the e2e packages that run a Python task or library file on the lowest
# Python minor version (3.11) and on the newest minor (the major.minor of
# `mise latest python`), each on the newest installed patch of that minor.
# The minors between them are not tested: a break shows on the lowest or the
# newest minor. A minor that the python3 of PATH has is skipped, because
# test:50-local already ran each package on it. A minor with no installed
# patch is installed first. Each run sets UV_PYTHON
# and puts the bin folder of that Python first on PATH, because some cases
# run python3 from PATH. Each minor gets its own Go build cache
# (<GOCACHE>-py3.N): `go test` keeps one input log for each package, so a
# shared cache would keep the result of the minor that ran last only.

import json
import os
import re
import subprocess
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, f"{os.environ['MISE_PROJECT_ROOT']}/.config/mise/tasks/_scripts")
import helpers  # noqa: E402

FLOOR = 11
PACKAGES = [
  "./e2e/repo/tasks/",
  "./e2e/repo/commands/",
  "./e2e/repo/pylib/",
  "./e2e/repo/migrate/",
  "./e2e/repo/detect/",
  "./e2e/repo/langtasks/",
  "./e2e/mac/",
  "./e2e/macostools/",
  "./e2e/migrations/",
]

# The tests never read the real config file of the user: the engine reads
# this path, which does not exist, so each setting has its default.
os.environ["BOOTSTRAP_CONFIG"] = "/nonexistent/bootstrap/config.toml"

root = os.environ["MISE_PROJECT_ROOT"]

# mise gives the tool folders of a task in a different order on each run, and
# `go test` keeps a result only for the same PATH. The tool folders of mise
# go in the order of their names, at the place of the first one.
dirs = os.environ.get("PATH", "").split(":")
tools = sorted(d for d in dirs if "/mise/installs/" in d)
stable = []
done_tools = False
for folder in dirs:
  if "/mise/installs/" in folder:
    if done_tools:
      continue
    stable.extend(tools)
    done_tools = True
  else:
    stable.append(folder)
os.environ["PATH"] = ":".join(stable)

go_flags = ["-timeout=30m"]
if os.environ.get("usage_all", "false") == "true":
  go_flags.append("-count=1")


def installed():
  """The newest installed patch of each Python 3 minor: {minor: install_path}.

  Only a plain X.Y.Z version counts; a prerelease, an rc or a free-threaded
  build is skipped.
  """
  out = subprocess.run(["mise", "ls", "--installed", "--json", "python"], capture_output=True, text=True, check=False)
  if out.returncode != 0:
    helpers.print_error("mise ls --installed --json python failed")
    sys.exit(1)
  best = {}
  for entry in json.loads(out.stdout or "[]"):
    m = re.fullmatch(r"3\.(\d+)\.(\d+)", entry.get("version", ""))
    if not m or not entry.get("install_path"):
      continue
    minor, patch = int(m.group(1)), int(m.group(2))
    if minor not in best or patch > best[minor][0]:
      best[minor] = (patch, entry["install_path"])
  return {minor: path for minor, (_, path) in best.items()}


helpers.print_header("Testing the tasks on the lowest and the newest Python minor version ...")

found = installed()
newest = None
try:
  latest = subprocess.run(["mise", "latest", "python"], capture_output=True, text=True, timeout=30, check=False)
  m = re.match(r"3\.(\d+)\.", latest.stdout.strip()) if latest.returncode == 0 else None
  if m:
    newest = int(m.group(1))
except subprocess.TimeoutExpired:
  pass
if newest is None:
  newest = max(found, default=None)
  helpers.print_warn(
    "mise latest python failed: the newest minor is the newest installed one"
    + (f", 3.{newest}" if newest is not None else "")
  )
if newest is None or newest < FLOOR:
  helpers.print_error("No Python minor version from 3.11 to test on")
  sys.exit(1)

# test:50-local runs each package on the python3 of PATH (the pin of the
# mise config), so a run on that minor here gives the same result again.
pinned = subprocess.run(
  ["python3", "-c", "import sys; print(sys.version_info.minor)"], capture_output=True, text=True, check=False
)
pinned = int(pinned.stdout.strip()) if pinned.returncode == 0 and pinned.stdout.strip().isdigit() else None
minors = [minor for minor in sorted({FLOOR, newest}) if minor != pinned]
if not minors:
  helpers.print_info(f"test:50-local already tested Python 3.{pinned}")
  sys.exit(0)
for minor in minors:
  if minor in found:
    continue
  helpers.print_wait(f"Installing Python 3.{minor} ...")
  if subprocess.run(["mise", "install", f"python@3.{minor}"], check=False).returncode != 0:
    helpers.print_error(f"mise install python@3.{minor} failed")
    sys.exit(1)
  found = installed()
  if minor not in found:
    helpers.print_error(f"No installed patch of Python 3.{minor} after mise install python@3.{minor}")
    sys.exit(1)

gocache = helpers.tool("go", "env", "GOCACHE", capture_output=True, text=True)
if gocache.returncode != 0 or not gocache.stdout.strip():
  helpers.print_error("go env GOCACHE failed")
  sys.exit(1)
gocache = gocache.stdout.strip()

failed = []
for minor in minors:
  bin_dir = f"{found[minor]}/bin"
  env = dict(os.environ)
  env["GOCACHE"] = f"{gocache}-py3.{minor}"
  env["UV_PYTHON"] = f"{bin_dir}/python3"
  env["PATH"] = f"{bin_dir}:{os.environ['PATH']}"
  helpers.print_subheader(f"Testing on Python 3.{minor} ...")
  rc = subprocess.run(
    ["gotestsum", "--format", "pkgname", "--", *go_flags, *PACKAGES], cwd=root, env=env, check=False
  ).returncode
  if rc != 0:
    failed.append(minor)

for minor in failed:
  helpers.print_error(f"Tests failed on Python 3.{minor}")
if failed:
  sys.exit(1)
helpers.line_sep1()
helpers.print_success("All tests passed on " + " and ".join(f"Python 3.{minor}" for minor in minors))
