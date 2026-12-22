#!/usr/bin/env python3
import os

os.execvp("mise", ["mise", "x", "--", "fnox", "-P", "app", "exec", "--", "./dump"])
