#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Verifies that source files carry an SPDX license identifier near the top.
set -euo pipefail

root="${1:-.}"
missing=0

while IFS= read -r -d '' file; do
  case "$file" in
    *.go) window=3 ;;
    *.sh) window=5 ;;
    Dockerfile) window=20 ;;
    *) continue ;;
  esac

  if ! head -n "$window" "$file" | grep -q "SPDX-License-Identifier"; then
    echo "missing SPDX header: ${file#./}" >&2
    missing=1
  fi
done < <(git ls-files -z -- "$root" | grep -zv '^$' || true)

exit "$missing"
