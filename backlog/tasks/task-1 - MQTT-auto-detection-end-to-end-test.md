---
id: TASK-1
title: MQTT auto-detection end-to-end test
status: Done
assignee: []
created_date: 2026-05-20 14:32
updated_date: "2026-12-09T20:06:59Z"
completed_date: "2026-12-09T20:06:59Z"
labels:
  - testing
  - mqtt
dependencies: []
references:
  - dev-docs/homeassistant/APPARMOR_RESEARCH.md
  - TODO.md
priority: high
ordinal: 1000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Test MQTT auto-detection via Supervisor API without manual config to fully validate AppArmor network unix permission works with bashio::services.
<!-- SECTION:DESCRIPTION:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Live getestet 2026-12-09: mqtt_host/user/password geleert -> Addon erkennt core-mosquitto:1883 und User addons ueber den Supervisor; danach Originalwerte wiederhergestellt und 11 Sensoren publiziert. Ursache der frueheren Fehlschlaege: einzelner Check ohne Retry + Supervisor-Bug #7212 (Service-Registry leer nach Boot).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
MQTT-Autoerkennung funktioniert und ist live belegt: mit leeren MQTT-Optionen findet das Addon core-mosquitto:1883 inkl. Credentials ueber den Supervisor. 0.3.2 haertet das mit 30s Retry und mqtt:want; Optionen danach wieder auf manuelle Konfiguration zurueckgestellt.
<!-- SECTION:FINAL_SUMMARY:END -->