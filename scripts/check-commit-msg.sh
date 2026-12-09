#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Enforce Conventional Commits on the commit message file passed by prek.
#
# Uses cocogitto when it is available (devcontainer/CI) and otherwise falls
# back to a strict subject-line check, so the hook also works on a host that
# only has the Go/Node toolchain.
set -euo pipefail

msg_file="${1:?commit message file missing}"

# Merge commits are exempt.
head -1 "${msg_file}" | grep -qE '^Merge ' && exit 0

if command -v cog >/dev/null 2>&1; then
  exec cog verify --file "${msg_file}"
fi

subject="$(head -1 "${msg_file}")"
pattern='^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-z0-9._-]+\))?!?: .+'

if ! printf '%s\n' "${subject}" | grep -qE "${pattern}"; then
  echo "not a Conventional Commit subject: ${subject}" >&2
  echo "expected e.g. 'fix(mqtt): reconnect on broker restart'" >&2
  exit 1
fi
