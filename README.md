# VEVOR Weather Station Bridge

[![CI](https://github.com/lenucksi/VevorWeatherbridge/actions/workflows/ci.yml/badge.svg)](https://github.com/lenucksi/VevorWeatherbridge/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/lenucksi/VevorWeatherbridge/branch/main/graph/badge.svg)](https://codecov.io/gh/lenucksi/VevorWeatherbridge)
[![Open your Home Assistant instance and show the add app repository dialog with a specific repository URL pre-filled.](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?url=https%3A%2F%2Fgithub.com%2Flenucksi%2FVevorWeatherbridge)

Your 7-in-1 weather station already uploads to Weather Underground. This **Home Assistant add-on** catches that upload on your LAN and turns it into **MQTT-discovery sensors** — no extra hardware, no cloud dependency, no reconfiguration of the station beyond one DNS entry.

It works with the hardware behind many brand names (VEVOR and other rebadged versions): the underlying station is OEM hardware from Fujian Youtong, and every branded variant speaks the same Weather Underground protocol. See [Hardware & Compatibility](docs/hardware.md).

## What it does

- **Intercepts** the station's `rtupdate.wunderground.com` upload via a DNS redirect
- **Publishes** 11 sensors + a 16-point compass attribute via MQTT auto-discovery, all grouped under one device
- **Optionally forwards** to real Weather Underground (`wu_forward`) — your existing WU feed keeps working

Honest limits:

- Works on **Home Assistant OS / Supervised** only (add-on, not Docker Compose)
- **One station per bridge instance** — multi-station is not supported yet ([#96](https://github.com/lenucksi/VevorWeatherbridge/issues/96))
- Requires **port 80** and a DNS redirect on your network (see [Network Setup](#network-setup))

## Status

Works as-is; maintenance is sporadic. No support or guarantees — see the disclaimer at the bottom. GPL-3.0.

## What you get

All sensors appear under a single device in Home Assistant:

| Sensor | Device Class | Unit (Metric) | Unit (Imperial) |
|--------|--------------|---------------|-----------------|
| Temperature | `temperature` | °C | °F |
| Humidity | `humidity` | % | % |
| Dew Point | `temperature` | °C | °F |
| Barometric Pressure | `pressure` | hPa | inHg |
| Wind Speed | `wind_speed` | km/h | mph |
| Wind Gust Speed | `wind_speed` | km/h | mph |
| Wind Direction | - | ° (with `cardinal` attribute, 16-point) | ° |
| Rainfall (hourly) | `precipitation` | mm | in |
| Daily Rainfall | `precipitation` | mm | in |
| UV Index | - | index | index |
| Solar Radiation | `irradiance` | W/m² | W/m² |

The Wind Direction sensor carries a `cardinal` attribute:

```yaml
state: 225
cardinal: "SW"
measured_on: "2024-01-15T14:30:00+01:00"
```

## Quick Start

Prerequisites:

1. **Home Assistant OS** or **Supervised**
2. **MQTT broker** — [Mosquitto broker add-on](https://github.com/home-assistant/addons/tree/master/mosquitto) recommended
3. **DNS redirect** for `rtupdate.wunderground.com` (Pi-hole, router, or similar)
4. **Port 80** — via reverse proxy (recommended) or direct mapping

Install:

1. **Add-on Store** → **⋮** → **Repositories** → add `<https://github.com/lenucksi/VevorWeatherbridge>`
2. **Install** "VEVOR Weather Station Bridge"
3. **Configure** options (defaults work with Mosquitto; see [DOCS.md](vevor-weatherbridge-go/DOCS.md) for every option)
4. **Set up port 80** (see [Network Setup](#network-setup))
5. **Configure DNS redirect** (see [DNS Setup](#dns-setup))
6. **Start** the add-on

After the station's first upload (it pushes every ~65–90 s), the sensors appear under one device in HA. Verify:

```bash
curl -H 'Host: rtupdate.wunderground.com' http://your-ha-ip/health
# Expected: OK
```

## Network Setup

### Traefik reverse proxy (recommended)

The station uploads to `rtupdate.wunderground.com` over **plain HTTP on port 80** and cannot follow an HTTPS redirect. Route that traffic through a reverse proxy that matches on the `Host` header, so other services can use ports 80/443 at the same time.

The reference setup uses the [Traefik app](https://github.com/boomam/home-assistant-addons) with the **file provider**: every route is a small YAML file, changes hot-reload, and the dashboard is available via the HA sidebar (Ingress).

> Never redirect `rtupdate.wunderground.com` to HTTPS — a 301/308 silently breaks the uploads.

1. Add the repo `https://github.com/boomam/home-assistant-addons` under **Settings → Apps → App Store**, install **Traefik** (binds port `80`; stop or remap anything else on that port).
2. Disable the app's automatic HTTP→HTTPS redirect: set `custom_config.use_config_file` and provide your own static file:

   ```yaml
   entryPoints:
     web:
       address: ":80"
     websecure:
       address: ":443"
   api:
     dashboard: true
     insecure: true
   providers:
     file:
       directory: "/config/traefik/dynamic"
   ```

3. Add the route, e.g. `/config/traefik/dynamic/vevor.yml`:

   ```yaml
   http:
     routers:
       vevor-weather:
         rule: "Host(`rtupdate.wunderground.com`)"
         entryPoints:
           - web        # plain HTTP only
         service: vevor-weather
     services:
       vevor-weather:
         loadBalancer:
           servers:
             # HA OS host gateway + the add-on's published host port
             - url: "http://172.30.32.1:8098"
   ```

   The add-on listens on container port `80`, published as host port `8098` by default — adapt if you changed it.

4. Verify with the `curl` command from [Quick Start](#quick-start).

Notes:

- HTTPS for other hostnames can use any ACME server Traefik supports, including an internal CA such as [step-ca](https://smallstep.com/docs/step-ca/) (`certificatesResolvers.<name>.acme.caServer`, root CA trusted by the app).
- If HA itself runs behind this proxy, enable **Settings → System → Network → HTTP server → Trust X-Forwarded-For** and add the proxy network under Trusted proxies. The bridge itself does not need this.
- Traefik's plain HTTP dashboard port (`8080`) can be unpublished if you only use the Ingress dashboard.

### Other ways to get port 80

- **Direct port mapping** — map port 80 straight to the add-on. Simple, but blocks port 80 for everything else (including emulated Hue): `ports: { "80/tcp": 80 }`
- **Nginx Proxy Manager** (legacy) — works, but database-backed UI and no custom ACME server. Create a proxy host for `rtupdate.wunderground.com`, scheme `http`, forward to `172.30.32.1` + the add-on's host port, and make sure it does **not** force HTTPS.

### DNS Setup

Redirect `rtupdate.wunderground.com` to your Home Assistant IP:

| Where | How |
|---|---|
| **Pi-hole** | Local DNS → DNS Records → `rtupdate.wunderground.com` → your HA IP |
| **AdGuard Home** | DNS rewrites → `rtupdate.wunderground.com` → your HA IP |
| **Router** | Local DNS / DNS Override → same entry |

Verify: `nslookup rtupdate.wunderground.com` should return your HA IP.

### Weather station configuration

On the station itself (AP-mode web UI, see [hardware docs](docs/hardware.md)):

1. Hold **BARO/−** for 3 s until the display shows `AP`, connect to SSID `WWS-XXXXXX`, open `<http://192.168.1.1>`
2. Enter your Wi-Fi credentials
3. Enable **Weather Underground** upload, enter any Station ID/Key (captured but ignored by this add-on)
4. Apply — the DNS redirect then routes the traffic to your local add-on

## Dashboard & Automation Examples

**Windrose card** (install [Lovelace Windrose Card](https://github.com/aukedejong/lovelace-windrose-card) via HACS):

```yaml
type: custom:windrose-card
title: Wind Rose
data_period:
  hours_to_show: 24
wind_direction_entity: sensor.weather_station_wind_direction
windspeed_entities:
  - entity: sensor.weather_station_wind_speed
  - entity: sensor.weather_station_wind_gust_speed
refresh_interval: 300
wind_direction_count: 16
center_calm_percentage: true
```

**Sensor card:**

```yaml
type: entities
title: Weather Station
entities:
  - entity: sensor.weather_station_temperature
  - entity: sensor.weather_station_humidity
  - entity: sensor.weather_station_barometric_pressure
  - entity: sensor.weather_station_wind_speed
  - entity: sensor.weather_station_wind_direction
```

**High wind alert:**

```yaml
automation:
  - alias: "High Wind Alert"
    trigger:
      - platform: numeric_state
        entity_id: sensor.weather_station_wind_gust_speed
        above: 50
    action:
      - service: notify.mobile_app
        data:
          title: "Weather Alert"
          message: "Wind gusts exceeding 50 km/h!"
```

**Rain detected:**

```yaml
automation:
  - alias: "Rain Detected"
    trigger:
      - platform: numeric_state
        entity_id: sensor.weather_station_rainfall
        above: 0
    action:
      - service: cover.close_cover
        target:
          entity_id: cover.patio_awning
```

## Troubleshooting

### No data received

1. Check the DNS redirect:

   ```bash
   nslookup rtupdate.wunderground.com
   # Should return your HA IP
   ```

2. Check the reverse proxy (if using): route must match `Host: rtupdate.wunderground.com` and must **not** redirect to HTTPS; check its access log for requests.
3. Check the add-on log: Settings → Add-ons → VEVOR Weather Station Bridge → Log.
4. Verify the port is reachable:

   ```bash
   curl http://your-ha-ip:8098/health
   # "OK" = add-on running and MQTT connected
   ```

### MQTT connection failed

1. Ensure the Mosquitto broker add-on is running
2. Check MQTT credentials if using an external broker
3. Restart both Mosquitto and this add-on

### Sensors not appearing

1. Verify the MQTT integration is configured
2. Listen for discovery messages: Developer Tools → MQTT → `homeassistant/sensor/#`
3. Wait 1–2 minutes for auto-discovery
4. Restart Home Assistant if needed

## Architecture

```mermaid
flowchart LR
    A["Weather station<br/>(OEM Fujian Youtong 7-in-1,<br/>any brand name)"] -->|"HTTP POST port 80<br/>rtupdate.wunderground.com"| B["DNS redirect<br/>(Pi-hole / router)"]
    B -->|"resolves to HA IP"| C["Traefik<br/>port 80, Host routing"]
    C -->|"proxy to host port 8098"| D["VevorWeatherbridge add-on"]
    D -->|"MQTT publish + discovery"| E["Mosquitto broker"]
    E -->|"entities under one device"| F["Home Assistant Core"]
    D -.->|"wu_forward:<br/>real IP via 8.8.8.8"| G["Weather Underground"]
```

## Hardware & Compatibility

The station behind the VEVOR label (and other brand names) is OEM hardware from Fujian Youtong — model families YT60231/YT60234 with WU-firmware. Tuya/Smart-Life variants (YT60307/YT60311) cannot send WU uploads. Battery status, indoor temp/humidity, and soil/lightning sensors are **not** available via the WU protocol. Details, field table, and sources: [docs/hardware.md](docs/hardware.md).

## Alternatives

| If you want… | Use |
|---|---|
| Forecast data and a real `weather.*` entity | [HA Weather Underground integration](https://www.home-assistant.io/integrations/weather_underground) (pulls from the WU cloud API; combinable with this add-on) |
| An Ecowitt-protocol gateway (GW2000/GW1200…) | [ecowitt2mqtt](https://www.home-assistant.io/integrations/ecowitt) — different protocol, not interchangeable |
| RF-only reception without the station's Wi-Fi | [rtl_433](https://github.com/merbanan/rtl_433) (Protocol 263) with an SDR — extra hardware |
| An existing WeeWX setup | [weewx-interceptor](https://github.com/whorfin/weewx-interceptor) |

## Development

```bash
go test ./...         # tests
golangci-lint run     # lint + security
go build ./...        # builds the single binary (vevor-weatherbridge-go/main.go)
```

Pre-commit hooks via [prek](prek.toml) (`go fmt`, lint, hadolint on the Dockerfile).

## License & Credits

Licensed under [GPL-3.0](LICENSE). Based on the Python [VevorWeatherbridge](https://github.com/C9H13NO3-dev/VevorWeatherbridge) by C9H13NO3-dev (CC0 origin) and an original relay script idea by [@vlovmx](https://github.com/vlovmx). Add-on framework by the Home Assistant team.

---

**Questions or issues?** [Open an issue](https://github.com/lenucksi/VevorWeatherbridge/issues) · Security: [SECURITY.md](.github/SECURITY.md) · [Sponsor this project](https://github.com/sponsors/lenucksi) if you need guaranteed responses or backports.

*Provided without support or guarantee of any kind. Do not use this for anything related to the safety or security of buildings, machinery, or human life.*
