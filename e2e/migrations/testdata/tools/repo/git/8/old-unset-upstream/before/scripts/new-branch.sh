#!/usr/bin/env bash
mise run git:worktree:create --trust "$1"
git branch --unset-upstream "$1"
