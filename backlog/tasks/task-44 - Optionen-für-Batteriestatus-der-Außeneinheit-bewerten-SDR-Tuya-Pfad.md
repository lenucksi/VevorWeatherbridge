---
id: TASK-44
title: Optionen für Batteriestatus der Außeneinheit bewerten (SDR/Tuya-Pfad)
status: To Do
assignee: []
created_date: "2026-12-09T14:52:05Z"
updated_date: "2026-12-09T14:52:07Z"
labels:
  - research
  - hardware
dependencies: []
references:
  - https://github.com/merbanan/rtl_433/blob/master/src/devices/vevor_7in1.c
  - https://github.com/lasdou/vevor-yt60311
documentation:
  - subagent-reports/2026-12-09-station-docs-research.md
priority: low
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Das WU-Protokoll überträgt keinen Batteriestatus; die Hardware meldet ihn aber über den 868/915-MHz-Funk (battery_ok) beziehungsweise als Tuya-Datenpunkt 123. Die Bridge kann ihn deshalb nicht aus dem bestehenden Upload ableiten. Ziel: Optionen für einen Batteriestatus in Home Assistant bewerten und eine Entscheidung dokumentieren, inklusive Aufwand, Risiko und Eignung für die WU-Firmware-Modelle, die die Bridge adressiert. Recherche: `subagent-reports/2026-12-09-station-docs-research.md` (Abschnitt 3.1).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Die Optionen sind mit Aufwand, Kosten und Risiko bewertet: rtl_433/SDR-Empfänger, Funktions-Bridge-Hardware, Tuya-Pfad und Verzicht.
- [ ] #2 Für jede Option steht fest, ob sie mit den WU-Firmware-Modellen funktioniert, die die Bridge unterstützt (Tuya-Firmware sendet kein WU-Protokoll).
- [ ] #3 Es gibt eine Empfehlung und eine dokumentierte Entscheidung (verfolgen oder nicht verfolgen) mit Begründung.
- [ ] #4 docs/hardware.md bleibt mit der Entscheidung konsistent: es wird keine Batterie-Funktion versprochen, die nicht umgesetzt ist.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Report lesen: `subagent-reports/2026-12-09-station-docs-research.md` Abschnitte 1.1, 2 und 3.1 (Batterie via RF-Flag und Tuya DP 123, kein WU-Feld).
2. Optionen belegen: rtl_433 `vevor_7in1.c` (Protocol 263, `battery_ok`), SDR-Hardware (z. B. RTL-SDR) am HA-Host, Tuya-Weg (YT60311, TCP 6668, DP 123) mit der Voraussetzung, dass Tuya-Firmware kein WU sendet.
3. Aufwand und Risiko je Option schätzen: zusätzliche Hardware, Empfangsqualität/Reichweite, Wartung eines zweiten Datenpfads, Auswirkung auf die Bridge-Architektur.
4. Empfehlung ableiten und als Backlog-Decision festhalten; bei nicht verfolgen genügt die Decision, kein Code.
5. Nur wenn die Entscheidung verfolgen lautet: Folge-Ticket für den gewählten Pfad anlegen (Hardware-Setup, MQTT-Publish, Tests) und hier nicht umsetzen.
6. docs/hardware.md-Gap-Zeile gegen die Entscheidung prüfen.
<!-- SECTION:PLAN:END -->