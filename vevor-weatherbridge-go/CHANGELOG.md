# Changelog

All notable changes to the VEVOR Weather Station Bridge (Go) will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.5](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.3.4...vevor-weatherbridge-go-v0.3.5) (2026-12-09)

### Features

* translated option names and descriptions (`translations/en.yaml`), so the
  configuration page no longer shows bare keys
* a README inside the app folder, which is what a store listing shows before
  installation

### Bug Fixes

* `run.sh` declares and exports separately (shellcheck SC2155, 17 places)
* dropped the explicit `startup`/`boot` values that only repeated the defaults
* `io.hass.arch` uses the documented order

## [0.3.4](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.3.3...vevor-weatherbridge-go-v0.3.4) (2026-12-09)

### Security

* tighten the AppArmor profile: it no longer grants every Linux capability
  (`capability,`) and no longer references a binary path that does not exist.
  The new profile was validated in enforce mode on a live install before this
  release, so the app starts, connects to MQTT and publishes under it

## [0.3.3](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.3.2...vevor-weatherbridge-go-v0.3.3) (2026-12-09)

### Features

* `adopt_station_id`: the station with this Weather Underground id keeps the
  configured device and therefore the existing entity lineage, so enabling
  multi-station mode no longer strands the history of the first station
* entities carry a `last_seen` attribute and a station that stays quiet for 30
  days produces one persistent notification. Values keep the last received
  reading meanwhile; nothing turns unknown just because an upload is overdue

### Bug Fixes

* no longer marks the configured device offline at startup in multi-station
  mode. A device is only offline when it says so, not because the bridge stopped
  feeding it

## [0.3.2](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.3.1...vevor-weatherbridge-go-v0.3.2) (2026-12-09)

### Bug Fixes

* MQTT auto-detection retries for up to 30 seconds instead of checking once.
  The broker registers itself with the Supervisor when it starts, which can
  happen after this app, and a single check then failed on a healthy system
* `mqtt:want` instead of `mqtt:need`: the Supervisor does not wait for `need`
  anyway, so the stricter declaration only implied a guarantee it never gave

## [0.3.1](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.3.0...vevor-weatherbridge-go-v0.3.1) (2026-12-09)

### Bug Fixes

* entity ids of a station device no longer repeat the device name
  (`has_entity_name`), so a station called `1234567890` produces
  `sensor.weather_station_1234567890_temperature`
* with `multi_station` enabled the configured device is marked offline at
  startup. Previously its entities kept their last values and looked healthy
  although the bridge no longer fed them

## [0.3.0](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.2.4...vevor-weatherbridge-go-v0.3.0) (2026-12-09)

### Features

* multi-station mode: with `multi_station` enabled, the Weather Underground
  `ID` parameter of an upload becomes the Home Assistant device id, so several
  uploaders get separate devices and no longer overwrite each other. Uploads
  without an ID keep landing on the configured device, and with
  `multi_station` off the behaviour is unchanged, including entity ids
* optional `station_password`: when set, uploads with a different password are
  acknowledged with `success` but not published, so unrelated uploaders are
  ignored without upsetting the station

## [0.2.4](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.2.3...vevor-weatherbridge-go-v0.2.4) (2026-12-09)

### Security

* pin both base images by digest. The tag alone lets a rebuilt upstream image
  slip in unnoticed; Renovate keeps the pins current.

## [0.2.3](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.2.2...vevor-weatherbridge-go-v0.2.3) (2026-12-09)

### Bug Fixes

* restore the proven AppArmor profile. Both rewritten variants denied reading
  `/init`, so the app could not start; the inherited profile is known to work
  in this container and keeps the security-rating point. Tightening it needs a
  complain-mode audit on a live install first (tracked separately)

## [0.2.2](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.2.1...vevor-weatherbridge-go-v0.2.2) (2026-12-09)

### Bug Fixes

* keep container-wide file access in the AppArmor profile. The strict variant
  denied `/init` and the app could not start at all; the profile now follows
  the structure of the official example (file access plus signal handling) and
  still drops the blanket `capability,` grant from the inherited profile

## [0.2.1](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.2.0...vevor-weatherbridge-go-v0.2.1) (2026-12-09)

### Bug Fixes

* restore a custom AppArmor profile with only the accesses this app needs.
  The previous profile granted every capability and pointed at a binary path
  that does not exist; removing it without a replacement dropped the app's
  security rating, because the Supervisor only awards that point while a
  profile is installed

## [0.2.0](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.8...vevor-weatherbridge-go-v0.2.0) (2026-12-09)

### Features

* publish as multi-arch app image on the current Home Assistant base image, with
  `io.hass.*` labels so the image works outside `build-image`

### Bug Fixes

* restrict `arch` to the architectures that are actually built and published
  (`amd64`, `aarch64`); `armv7`, `armhf` and `i386` were listed but never built
* bump `golang.org/x/net`, `golang.org/x/sync`, `paho.mqtt.golang` and
  `gorilla/websocket` (GO-2026-6278) to clear all known vulnerabilities
* drop the unused `map: config:rw` mount

### Security

* pull current Alpine package updates into the runtime layer and drop the
  unused `tempio` helper from the HA base image: the built image now reports
  no critical or high CVEs in trivy

### Removed

* deprecated `build.json` (build configuration now lives in the Dockerfile)
* the inherited `apparmor.txt`, which granted every capability and pointed at
  a binary path that does not exist

## [0.1.8](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.7...vevor-weatherbridge-go-v0.1.8) (2026-02-24)

### Bug Fixes

* inject correct version into Go binary at build time via ldflags ([9e1aaaf](https://github.com/lenucksi/VevorWeatherbridge/commit/9e1aaaf253e64f20a7db03a3fdfab88ec5169f2b))

## [0.1.7](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.6...vevor-weatherbridge-go-v0.1.7) (2026-02-24)

### Features

* add state_class to all MQTT Discovery sensors for Long-Term Statistics ([726bbc9](https://github.com/lenucksi/VevorWeatherbridge/commit/726bbc9761002fa9eb3a90c250f36bfc698cd13e))

## [0.1.6](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.5...vevor-weatherbridge-go-v0.1.6) (2026-02-07)

### Features

* add native Go fuzzing tests for input parsing and conversions ([20b4383](https://github.com/lenucksi/VevorWeatherbridge/commit/20b43835ccf7e0f94fdedfb48f180f87ede6766c))

## [0.1.5](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.4...vevor-weatherbridge-go-v0.1.5) (2025-12-01)

### Bug Fixes

* add error handling for MQTT availability status publishing ([f57acbe](https://github.com/lenucksi/VevorWeatherbridge/commit/f57acbebe659af9cc01a3e4b4c7f3b1444c3e5b3))
* handle non-zero-padded timestamps from weather station ([6765335](https://github.com/lenucksi/VevorWeatherbridge/commit/67653354aa65c0f1103904825a671469a63d1355))

## [0.1.4](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.3...vevor-weatherbridge-go-v0.1.4) (2025-11-29)

### Features

* **security:** re-add AppArmor profile with Supervisor API support ([d1c7dd5](https://github.com/lenucksi/VevorWeatherbridge/commit/d1c7dd58ddd86c53c19e93688f0f694dddeed353))

### Bug Fixes

* **go:** normalize timestamps with single-digit time components ([d1c7dd5](https://github.com/lenucksi/VevorWeatherbridge/commit/d1c7dd58ddd86c53c19e93688f0f694dddeed353))

## [0.1.3](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.2...vevor-weatherbridge-go-v0.1.3) (2025-11-24)

### Bug Fixes

* **security:** remove AppArmor profiles blocking Supervisor API ([6978c05](https://github.com/lenucksi/VevorWeatherbridge/commit/6978c0525cbb747bc7cb242ae33ccd9040716b89))

## [0.1.2](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.1...vevor-weatherbridge-go-v0.1.2) (2025-11-24)

### Bug Fixes

* **mqtt:** improve MQTT configuration detection and error messages ([ff2494a](https://github.com/lenucksi/VevorWeatherbridge/commit/ff2494a084f9759ea16eaa5146b5fef12fb3fc64))
* **security:** update AppArmor profiles for HAOS compatibility ([8860140](https://github.com/lenucksi/VevorWeatherbridge/commit/8860140cb733575e9269c9cfeb0f050b60fbcc6e))

## [0.1.1](https://github.com/lenucksi/VevorWeatherbridge/compare/vevor-weatherbridge-go-v0.1.0...vevor-weatherbridge-go-v0.1.1) (2025-11-23)

### Features

* add Go implementation of VEVOR Weather Station Bridge ([569ea2f](https://github.com/lenucksi/VevorWeatherbridge/commit/569ea2fafa92d5e78547388147fe8a1aabe2676e))
* **go:** add AppArmor security profile for Go addon ([6c9494c](https://github.com/lenucksi/VevorWeatherbridge/commit/6c9494c8b1ce436f008a59d31ad97690e7f8f0b3))

### Bug Fixes

* **go:** resolve golangci-lint errcheck warnings ([d1bd6be](https://github.com/lenucksi/VevorWeatherbridge/commit/d1bd6be799d6a2bdfc39ab096283dbf0fa877f47))
* **linter:** codelinting changes Docker,Py,GHA ([dd6a8d9](https://github.com/lenucksi/VevorWeatherbridge/commit/dd6a8d95e16a102d8aa0e62794de73c7f445cbfb))
* **markdown:** markdown linting fixes ([d800575](https://github.com/lenucksi/VevorWeatherbridge/commit/d8005750dfc4dac90ad400db5e9c54129fd5044b))

## [0.1.0] - 2024-XX-XX

### Added

* Initial Go implementation of the VEVOR Weather Station Bridge
* HTTP endpoint at `/weatherstation/updateweatherstation.php`
* MQTT publishing with Home Assistant MQTT Discovery
* All 11 weather sensors (temperature, humidity, pressure, wind, rain, UV, solar)
* Unit conversions (Fahrenheit→Celsius, inHg→hPa, mph→km/h, inches→mm)
* 16-point compass rose for wind direction
* Weather Underground forwarding with DNS bypass
* Configurable logging levels
* Health check endpoint at `/health`
* Full feature parity with Python version

### Technical Details

* Pure Go implementation with single external dependency (paho.mqtt.golang)
* Multi-stage Docker build with minimal runtime image
* ~15 MB image size vs ~150 MB for Python version
* Support for all 5 Home Assistant architectures (amd64, armv7, aarch64, armhf, i386)
