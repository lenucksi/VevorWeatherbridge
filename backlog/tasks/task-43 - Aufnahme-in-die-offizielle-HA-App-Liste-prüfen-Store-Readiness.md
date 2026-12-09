---
id: TASK-43
title: Aufnahme in die offizielle HA-App-Liste prüfen (Store-Readiness)
status: To Do
assignee: []
created_date: "2026-12-09T14:51:31Z"
updated_date: "2026-12-09T14:51:43Z"
labels:
  - addon
  - docs
dependencies: []
references:
  - https://contributors.home-assistant.io/apps/first-contribution/
  - https://github.com/home-assistant/addons
documentation:
  - subagent-reports/2026-12-09-marketplace-assets-research.md
priority: medium
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Das Repository ist derzeit ein Custom-Repository (`repository.yaml`); Nutzer müssen die URL selbst hinzufügen. HA 2026.11 hat HACS als Marketplace in Core integriert, der Marketplace installiert aber ausdrücklich keine Apps; die offizielle App-Liste ist `home-assistant/addons` und wird nur per Pull Request befüllt. Ziel: eine belegte Entscheidung, ob ein PR dorthin verfolgt wird, plus Abgleich des Repos gegen die Aufnahmekriterien. Zusätzlich soll auf den store-sichtbaren Flächen klar werden, dass die Station OEM-Hardware von Fujian Youtong ist, die unter vielen Markennamen verkauft wird. Recherche: `subagent-reports/2026-12-09-marketplace-assets-research.md`.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Es liegt eine dokumentierte Entscheidung vor, ob ein Pull Request an home-assistant/addons verfolgt wird, mit Begründung (Nischen-Vendor-App, Review- und CI-Aufwand) und Quellenverweis.
- [ ] #2 Eine Readiness-Checkliste dokumentiert je Kriterium erfüllt oder nicht erfüllt: gültige repository.yaml, vollständige config.yaml, arch-Liste deckungsgleich mit den in CI gebauten Images, vorhandene DOCS/CHANGELOG/LICENSE/AppArmor-Dateien, funktionierendes Icon und Logo.
- [ ] #3 Die App-Store-Seite zeigt Beschreibung, Installationsschritte und einen Repository-Badge; die Repo-Root-README allein genügt dafür nicht.
- [ ] #4 App-Store-Seite und docs/hardware.md benennen die OEM-Herkunft (Fujian Youtong) und die Wiedervermarktung unter mehreren Markennamen.
- [ ] #5 Nicht anwendbare Mechanismen (HACS-/Marketplace-Katalog, brand-Verzeichnis, hacs.json) sind als nicht anwendbar festgehalten und werden nicht eingeführt.
- [ ] #6 Die getroffenen Aussagen sind auf die im Recherche-Report zitierten Quellen zurückgeführt.
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Report `subagent-reports/2026-12-09-marketplace-assets-research.md` lesen (Befunde A-E, Quellenliste am Ende).
2. Jedes Aufnahmekriterium gegen das Repo prüfen: `repository.yaml`, `vevor-weatherbridge-go/config.yaml` (arch, image, slug, version), `.github/workflows/build-addon.yml` (tatsächlich gebaute Arches), Dateien im App-Ordner (DOCS/CHANGELOG/LICENSE/apparmor/icon/logo) und README im App-Ordner.
3. Lücken schließen, die die Store-Seite betreffen: README im App-Ordner mit Install-Schritten und My-Link-Badge (`supervisor_add_addon_repository`); OEM-Herkunft dort und in `docs/hardware.md` nennen. Die arch-Liste nur anfassen, wenn sie von den gebauten Images abweicht (Stand 2026-12-09: amd64 + aarch64, deckungsgleich).
4. Entscheidung als Backlog-Decision (oder Abschnitt in docs) festhalten: PR an home-assistant/addons ja/nein, mit Aufwand und Review-Risiko.
5. Optional und nicht blockierend: GitHub Social Preview ist ein GitHub-UI-Setting (nicht im Repo) und bleibt offener Punkt für den Betreiber; `translations/en.yaml` + `de.yaml` nur, wenn der Konfig-Dialog Priorität bekommt.
6. Keine Marketplace- oder HACS-Artefakte anlegen.
<!-- SECTION:PLAN:END -->