---
id: TASK-45
title: Dokumentieren, dass der DST-Anzeigefehler der Station die Datenkette
  nicht betrifft
status: Done
assignee: []
created_date: "2026-12-09T14:52:12Z"
updated_date: "2026-12-10T09:32:12Z"
completed_date: "2026-12-10T09:32:12Z"
labels:
  - documentation
  - hardware
dependencies: []
references:
  - https://blog.zazolabs.com/vevor-7-in-1-weather-station-send-data-to-windy-and-home-assistant
  - docs/hardware.md
documentation:
  - subagent-reports/2026-12-09-station-docs-research.md
priority: low
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Die Station zeigt während der Sommerzeit die lokale Uhrzeit um eine Stunde versetzt an (Firmware-Fehler im Display). Die Uploads selbst tragen korrektes UTC; die Bridge leitet den Messzeitpunkt über die konfigurierte Zeitzone daraus ab, die Datenkette ist also korrekt (belegt). Für Nutzer und Issue-Leser sieht das wie ein Datenfehler aus. Ziel: eine Doku-Ergänzung, die Anzeige und Datenkette auseinanderhält, ohne Code-Änderung. Betroffen: `docs/hardware.md` und `README.md`.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/hardware.md erklärt den Fehler als reines Anzeigeproblem: das Display zeigt lokale Zeit ohne korrekte DST-Verschiebung, dateutc im Upload ist UTC, kein Messwert wird verschoben.
- [ ] #2 Die README enthält einen kurzen nutzerseitigen Hinweis (Troubleshooting oder Kompatibilität) mit Verweis auf die ausführliche Doku.
- [ ] #3 Die Doku nennt den Beleg (Vergleich Display gegen dateutc/measured_on aus dem eigenen Capture) und markiert, was nicht verifiziert ist.
- [ ] #4 Das dokumentierte Verhalten deckt sich mit dem bestehenden Code; eine Code-Änderung ist nicht Teil dieses Tickets.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Beleglage zusammenführen: eigener Capture (dateutc in UTC), Beobachtung der Anzeige (+1 h während DST), Abgleich mit `subagent-reports/2026-12-09-station-docs-research.md` Abschnitt 1.3. Dort ist die Fremdquelle ZazoLabs als DST-Bug im dateutc zitiert; die eigene Beobachtung sagt: Uploads korrekt, nur Display falsch. Den Widerspruch in der Doku explizit auflösen und die eigene Messung als maßgeblich kennzeichnen.
2. `docs/hardware.md`: Abschnitt Station quirks beziehungsweise What does not work um einen Eintrag Display time during DST ergänzen; Quelle (ZazoLabs plus eigener Capture) nennen.
3. `README.md`: kurzen Hinweis im Troubleshooting (Zeit in App oder Display weicht ab) mit Link auf `docs/hardware.md` aufnehmen.
4. Keine Code-Änderung; Abschluss über Markdown-Lint (`prek run rumdl` beziehungsweise `prek run --all-files`).
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Umgesetzt: docs/hardware.md hat den Abschnitt 'Clock display and DST' - Anzeige der Station laeuft in der Sommerzeit eine Stunde falsch, die Uploads sind UTC und der Messzeitpunkt wird korrekt in die konfigurierte Zeitzone umgerechnet. Kein Code-Change noetig.
<!-- SECTION:FINAL_SUMMARY:END -->