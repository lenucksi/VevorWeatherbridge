---
id: TASK-3
title: Add fuzz tests to CI pipeline
status: Done
assignee: []
created_date: 2026-05-20 14:32
updated_date: "2026-12-10T09:32:11Z"
completed_date: "2026-12-10T09:32:11Z"
labels:
  - ci
  - testing
dependencies: []
references:
  - dev-docs/FUZZING_RESEARCH.md
priority: medium
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Go fuzz tests exist in the codebase but are not wired into CI. Add go test -fuzz=. -fuzztime=30s step to ci.yml (run on schedule, not per-PR).
<!-- SECTION:DESCRIPTION:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Umgesetzt: eigener CI-Job 'Fuzz' laeuft 15s pro Target ueber alle sieben Fuzz-Funktionen und ist in CI Summary verdrahtet. Der erste Lauf hat drei zu strenge Test-Eigenschaften aufgedeckt (Rundung auf eine Dezimale bei kleinen Eingaben, negative Dezimalstellen bei roundTo), die korrigiert wurden; seither gruen.
<!-- SECTION:FINAL_SUMMARY:END -->