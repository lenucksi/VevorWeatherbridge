---
id: TASK-42
title: "Multi-Station-Support: WU-Uploads pro Station trennen (Issue #96)"
status: Done
assignee: []
created_date: "2026-12-09T14:51:15Z"
updated_date: "2026-12-09T20:04:01Z"
completed_date: "2026-12-09T20:04:01Z"
labels:
  - feature
  - mqtt
  - homeassistant
dependencies: []
references:
  - https://github.com/lenucksi/VevorWeatherbridge/issues/96
  - docs/hardware.md
documentation:
  - vevor-weatherbridge-go/DOCS.md
priority: high
ordinal: 26000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Die Bridge wertet heute jeden WU-Upload als dasselbe Gerät (`weather_station`): der `ID`-Query-Parameter der Station wird ignoriert. Betreiben zwei Stationen im selben Netz dieselbe Bridge, überschreiben sich ihre Messwerte in Home Assistant und die Entitäten springen zwischen den Standorten. Ziel: jede Station wird als eigenes HA-Gerät mit eigenen Sensoren geführt, identifiziert über `ID`; `PASSWORD` kann optional als Zuordnungs-/Filterkriterium dienen. Bestandsinstallationen mit einer Station müssen unverändert weiterlaufen. Betroffen sind `vevor-weatherbridge-go/handler.go`, `sensors.go`, `mqtt.go`, `config.go` sowie `config.yaml`/`run.sh` (Optionen) und die Doku. Umgebung: Go 1.26, Tests mit `go test ./...`, lokale Gates über `prek`; Issue #96 in lenucksi/VevorWeatherbridge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Zwei Stationen, die denselben Bridge-Endpunkt besenden, erscheinen in Home Assistant als zwei getrennte Geräte mit getrennten Sensoren; ihre Messwerte überschreiben sich nicht.
- [ ] #2 Die Gerätezuordnung folgt dem ID-Query-Parameter; Uploads ohne ID laufen wie bisher auf das Standardgerät.
- [ ] #3 PASSWORD kann optional als Allowlist-/Zuordnungskriterium konfiguriert werden; bei gesetzter Allowlist werden Uploads mit unbekannter ID oder falschem Passwort nicht veröffentlicht (Station erhält weiterhin HTTP 200), und der Vorfall wird ohne Passwortwert geloggt.
- [ ] #4 Bestehende Installationen mit einer Station behalten nach dem Update ihre bisherigen HA-Entitäten (keine doppelten oder verwaisten Geräte/Entitäten).
- [ ] #5 Tabellengetriebene Tests decken mindestens ab: zwei verschränkte Stationen, fehlende ID, unbekannte ID mit und ohne Allowlist, falsches Passwort, Topics/Discovery-Payloads pro Station.
- [ ] #6 DOCS.md und die Optionsbeschreibungen erklären die Multi-Station-Einrichtung inklusive ID/PASSWORD-Semantik; docs/hardware.md führt mehrere Uploader nicht mehr als nicht unterstützt.
- [ ] #7 Kein Passwortwert erscheint in Logs oder Fehlermeldungen.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Ist-Stand lesen: handler.go (Query-Parsing, measured_on), sensors.go (11 Felder), mqtt.go (Topics/Discovery, DeviceID), config.go (DeviceID aus DEVICE_NAME), run.sh (Env-Mapping), handler_test.go/mqtt_test.go (Teststil).
2. Stationsidentität einführen: ID aus dem Query lesen und zu einem stabilen Slug normalisieren (lowercase, [a-z0-9_-], Länge begrenzt); ohne ID den bisherigen Geräte-Slug verwenden (Legacy-Pfad, ein Gerät).
3. Konfiguration: neue Option stations als Liste aus {id, name, password?} in config.yaml (options+schema), in run.sh per bashio/jq als JSON exportieren, in config.go in eine Map parsen. Leere Liste = Legacy-Verhalten (alle IDs akzeptieren, Anzeigename = device_name).
4. MQTT: Topic-Helfer und Discovery-Payloads pro Station parametrisieren (Device-Identifier/Name je Station); der Legacy-Fall muss byte-gleich zu heute bleiben, damit Unique IDs stabil sind.
5. Handler: Station auflösen, Allowlist prüfen, pro Station publizieren; WU-Forwarding unverändert weiterreichen.
6. Tests: Tabelle für die Stationsauflösung (ID fehlt/unbekannt/ungültige Zeichen/Allowlist-Treffer und -Fehltreffer/falsches Passwort) plus Handler-Test mit zwei verschränkten IDs; Discovery-/Topic-Payloads je Station prüfen; Log-Ausgabe auf Passwort-Leck prüfen.
7. Doku: DOCS.md-Optionsliste, README-Abschnitt zu mehreren Stationen, docs/hardware.md-Zeile Multiple uploaders ersetzen.
8. Gates: gofmt, golangci-lint, go test ./..., bunx aislop ci --staged vevor-weatherbridge-go (Score 100).
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Umgesetzt und verifiziert: 0.3.0 multi_station (ID -> eigenes Geraet), 0.3.1 has_entity_name + altes Geraet offline, 0.3.3 adopt_station_id + last_seen + 30-Tage-Notification. Live-Nachweis: zwei Stationen (1234567890, GARTEN01) getrennt, 11 Sensoren je Geraet; adopt_station_id haelt die bestehenden Entity-IDs samt Historie (Migration mit Backup 5d9aab1e). Issue #96 kommentiert.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Multi-Station-Support implementiert (0.3.0/0.3.1/0.3.3): ID wird Geraete-ID, station_password optional als Allowlist, adopt_station_id erhaelt bestehende Entities und Historie. Live verifiziert mit zwei Stationen und einer migrierten Bestandsinstallation (Backup vorher angelegt und geprueft). Issue #96 kommentiert.
<!-- SECTION:FINAL_SUMMARY:END -->