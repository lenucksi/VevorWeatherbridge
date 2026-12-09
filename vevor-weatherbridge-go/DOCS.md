# VEVOR Weather Station Bridge (Go)

This is a Go implementation of the VEVOR Weather Station Bridge for Home Assistant.

## Overview

This add-on intercepts weather data from VEVOR weather stations (which use the Weather Underground protocol) and publishes it to Home Assistant via MQTT with auto-discovery support.

## Requirements

1. **MQTT Broker**: The Mosquitto broker add-on or an external MQTT broker
2. **DNS Redirect**: Configure your router/DNS to redirect `rtupdate.wunderground.com` to your Home Assistant IP address

## Reverse Proxy and Port 80

The station uploads to `rtupdate.wunderground.com` over **plain HTTP on port 80** and cannot follow an HTTPS redirect. Put a reverse proxy on port 80 that matches the incoming `Host` header and forwards to this add-on's host port (the container listens on port `80` and publishes it as a host port, default `8098` - see the app's **Network** settings).

Reference route with the [Traefik app](https://github.com/boomam/home-assistant-addons) using the file provider (YAML, hot-reload):

```yaml
http:
  routers:
    vevor-weather:
      rule: "Host(`rtupdate.wunderground.com`)"
      entryPoints: [web]        # plain HTTP only - never redirect this host to HTTPS
      service: vevor-weather
  services:
    vevor-weather:
      loadBalancer:
        servers:
          - url: "http://172.30.32.1:8098"   # Docker host gateway + published host port
```

With the app's default static configuration, all HTTP traffic is redirected to HTTPS, which breaks the upload. Disable that redirect via `custom_config.use_config_file` as described in the repository README, section "Network Setup".

Quick check:

```bash
curl -H 'Host: rtupdate.wunderground.com' http://your-ha-ip/health
# Expected: OK
```

## Installation

1. Add this repository to your Home Assistant add-on store
2. Install the "VEVOR Weather Station Bridge (Go)" add-on
3. Configure the add-on options (see Configuration below)
4. Start the add-on

## Configuration

| Option | Description | Default |
|--------|-------------|---------|
| `device_name` | Name shown in Home Assistant | "Weather Station" |
| `device_manufacturer` | Manufacturer name | "VEVOR" |
| `device_model` | Model name | "7-in-1 Weather Station" |
| `units` | Unit system: `metric` or `imperial` | "metric" |
| `mqtt_host` | MQTT broker host (leave empty for auto-detect) | "" |
| `mqtt_port` | MQTT broker port | 1883 |
| `mqtt_user` | MQTT username (leave empty for auto-detect) | "" |
| `mqtt_password` | MQTT password (leave empty for auto-detect) | "" |
| `mqtt_prefix` | MQTT discovery prefix | "homeassistant" |
| `timezone` | Timezone for timestamps | "Europe/Berlin" |
| `wu_forward` | Forward data to Weather Underground | false |
| `wu_username` | Weather Underground station ID | "" |
| `wu_password` | Weather Underground password | "" |
| `log_level` | Logging level: DEBUG, INFO, WARNING, ERROR | "INFO" |
| `multi_station` | One Home Assistant device per uploading station, keyed by the upload's `ID` parameter. Off keeps every upload on one device, exactly as before | false |
| `adopt_station_id` | Weather Underground `ID` whose uploads keep the configured device and its existing entities, so enabling `multi_station` preserves history | "" |
| `station_password` | Optional allowlist: when set, only uploads with this `PASSWORD` are published (they are still acknowledged with `success`) | "" |

### Running more than one station

With `multi_station` enabled, each distinct Weather Underground `ID` becomes its
own Home Assistant device (`Weather Station (<id>)`) with its own sensors and
history, so two stations no longer overwrite each other. Uploads without an `ID`
keep landing on the configured `device_name` device, which is also what happens
when `multi_station` is off.

Set `adopt_station_id` to the Weather Underground ID of the station you already
use when you turn on `multi_station`: that station keeps the configured device
and its existing entities, so its history and entity ids survive. Every other
station gets its own device.

Entities carry a `last_seen` attribute. A station that has not uploaded for 30
days produces one notification; its values keep the last reading in the
meantime. Nothing becomes unknown just because an upload is late.

Set `station_password` if other uploaders on the same network should be ignored:
matching uploads are published, everything else is answered with `success` and
dropped. The password is never logged.

## Sensors

The following sensors are automatically created in Home Assistant:

- **Temperature** - Current temperature
- **Humidity** - Relative humidity
- **Barometric Pressure** - Atmospheric pressure
- **Dew Point** - Dew point temperature
- **Wind Speed** - Current wind speed
- **Wind Gust Speed** - Maximum gust speed
- **Wind Direction** - Wind direction in degrees (with cardinal direction attribute)
- **Rainfall** - Hourly rainfall
- **Daily Rainfall** - Daily accumulated rainfall
- **UV Index** - UV radiation index
- **Solar Radiation** - Solar irradiance

## DNS Setup

Your weather station sends data to `rtupdate.wunderground.com`. You need to redirect this to your Home Assistant IP.

### Using Pi-hole / AdGuard Home

Add a DNS rewrite/local DNS entry:

- Domain: `rtupdate.wunderground.com`
- IP: Your Home Assistant IP address

### Using Router DNS

Most routers support custom DNS entries. Add:

- Hostname: `rtupdate.wunderground.com`
- IP: Your Home Assistant IP

## Weather Underground Forwarding

If you still want your data to appear on Weather Underground while using this add-on:

1. Set `wu_forward: true`
2. Enter your Weather Underground Station ID and Password
3. The add-on will forward data after processing

The add-on uses Google DNS (8.8.8.8) to resolve the real Weather Underground IP, bypassing your local DNS redirect.

## Differences from Python Version

This Go implementation is a single static binary — no Python runtime or pip dependencies. It is the version packaged as this add-on.

Both versions produce identical MQTT messages and are fully compatible.

## Troubleshooting

### No data appearing

1. Check the add-on logs for incoming requests
2. Verify DNS redirect is working: `nslookup rtupdate.wunderground.com`
3. Ensure your weather station is configured to send data to Weather Underground

### MQTT connection issues

1. Verify Mosquitto broker is running
2. Check MQTT credentials if using authentication
3. Try setting explicit `mqtt_host` if auto-detect fails

### Health Check

The add-on exposes a health endpoint at `/health` which returns:

- `200 OK` - MQTT connected and operational
- `503 Service Unavailable` - MQTT disconnected

## Third-party licenses

This app is GPL-3.0-or-later. Every third-party component it ships is
attributed inside the package: the full license texts of all Go modules and
Alpine packages are installed in the container at

```text
/usr/share/doc/weatherbridge/licenses/
```

To read them, open the app's terminal (or any shell inside the container) and
list that directory. The set of components follows the two base images and
`go.mod`, so it is regenerated with every release.

## Support

No support or guarantees. Report issues (with logs and what you already checked) at: <https://github.com/lenucksi/VevorWeatherbridge/issues>
