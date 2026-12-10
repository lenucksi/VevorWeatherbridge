---
id: TASK-4
title: Add SPDX header verification to CI
status: Done
assignee: []
created_date: 2026-05-20 14:32
updated_date: "2026-12-10T09:32:12Z"
completed_date: "2026-12-10T09:32:12Z"
labels:
  - ci
  - licensing
dependencies: []
references:
  - dev-docs/licensing/SPDX_HEADERS_ADDED.md
priority: low
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Add a CI check that verifies all Go source files carry the GPL-3.0-or-later SPDX header, preventing regression.
<!-- SECTION:DESCRIPTION:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Umgesetzt: scripts/check-spdx.sh prueft Go-, Shell- und Dockerfile-Dateien auf SPDX-Identifier, laeuft als prek-Hook und im Lint-Job der CI. Zwei Dateien (check-commit-msg.sh, run.sh) hatten den Header nicht und wurden nachgezogen.
<!-- SECTION:FINAL_SUMMARY:END -->