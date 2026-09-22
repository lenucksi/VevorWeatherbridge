# VEVOR Weather Station Bridge

[![CI](https://github.com/lenucksi/VevorWeatherbridge/actions/workflows/ci.yml/badge.svg)](https://github.com/lenucksi/VevorWeatherbridge/actions/workflows/ci.yml)

A **Home Assistant Add-on** that intercepts weather data from VEVOR 7-in-1 Wi-Fi weather stations (or any station using Weather Underground format) and forwards it to Home Assistant via **MQTT Discovery**.

## Important

No support or guarantees for function, safety or security of any sorts.
Expect that this software will kill your dog and eat it.

It is explicitly forbidden to use it for any purpose that would be, direct or indirectly, be connected to anything that would be related to safety or security of building, entity, machinery, human life, etc. You have been warned.

## Features

- **Home Assistant Add-on**: One-click installation from add-on repository
- **MQTT Auto-Discovery**: Sensors automatically appear in Home Assistant
- **Device Grouping**: All sensors grouped under one weather station device
- **Unit Conversion**: Metric or imperial units
- **16-Point Compass Rose**: Wind direction with cardinal directions (N, NNE, NE, etc.)
- **Weather Underground Forwarding**: Optional - keep uploading to WU while also using locally
- **Multi-Architecture**: amd64, armv7, aarch64, armhf, i386
- **Auto MQTT Detection**: Works automatically with HA's Mosquitto broker

## Quick Start

### Prerequisites

1. **Home Assistant OS** or **Home Assistant Supervised**
2. **MQTT Broker** - [Mosquitto broker add-on](https://github.com/home-assistant/addons/tree/master/mosquitto) recommended
3. **DNS Redirect** - Pi-hole, router DNS override, or similar
4. **Port 80 Access** - Via [Traefik reverse proxy](#traefik-reverse-proxy-setup-recommended) or direct port mapping

### Installation

1. **Add the repository** to Home Assistant:
   - Go to **Settings** → **Add-ons** → **Add-on Store**
   - Click **⋮** (top right) → **Repositories**
   - Add: `https://github.com/lenucksi/VevorWeatherbridge`

2. **Install** "VEVOR Weather Station Bridge"

3. **Configure** the add-on (see [Configuration](#configuration))

4. **Set up port 80** access (see [Traefik Reverse Proxy Setup](#traefik-reverse-proxy-setup-recommended))

5. **Configure DNS redirect** (see [DNS Setup](#dns-setup))

6. **Start** the add-on

## Configuration

### Basic Options

```yaml
device_name: "Weather Station"
device_manufacturer: "VEVOR"
device_model: "7-in-1 Weather Station"
units: "metric"
timezone: "Europe/Berlin"
log_level: "INFO"
```

### MQTT Options

Leave empty for auto-detection (recommended with Mosquitto add-on):

```yaml
mqtt_host: ""
mqtt_port: 1883
mqtt_user: ""
mqtt_password: ""
mqtt_prefix: "homeassistant"
```

### Weather Underground Forwarding (Optional)

```yaml
wu_forward: true
wu_username: "YOUR_STATION_ID"
wu_password: "YOUR_STATION_KEY"
```

## Network Setup

### Traefik Reverse Proxy Setup (Recommended)

The weather station uploads to `rtupdate.wunderground.com` over **plain HTTP on port 80** and cannot follow an HTTPS redirect. Route that traffic through a reverse proxy that matches on the `Host` header, so other services can use ports 80/443 at the same time.

The reference setup for this add-on uses the [Traefik app](https://github.com/boomam/home-assistant-addons) with the **file provider**: every route is a small YAML file, changes hot-reload without restarting the app, and the dashboard is available through the Home Assistant sidebar (Ingress).

> **Important:** Never redirect `rtupdate.wunderground.com` to HTTPS. The station only speaks plain HTTP; a 301/308 silently breaks the uploads.

#### Step 1: Install the Traefik app

1. Add the repository:
   - **Settings** → **Apps** → **App Store** → **⋮** → **Repositories**
   - Add: `https://github.com/boomam/home-assistant-addons`

2. Install **Traefik**. It binds port `80` (and optionally `443`). Stop or remap any other app that already occupies these ports (for example Nginx Proxy Manager).

3. Keep the default `dynamic_configuration_path` (`/config/traefik/`) or point it to your own directory.

#### Step 2: Disable the app's automatic HTTP to HTTPS redirect

The static configuration shipped with the app redirects **all** HTTP traffic on the `web` entrypoint to HTTPS, which would break the station. Use the app option `custom_config.use_config_file` and provide your own static file (for example `/config/traefik/traefik.yaml`) without the redirect:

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

#### Step 3: Add the route (dynamic configuration)

Create `vevor.yml` inside the dynamic directory watched by the file provider (for example `/config/traefik/dynamic/vevor.yml`):

```yaml
http:
  routers:
    vevor-weather:
      rule: "Host(`rtupdate.wunderground.com`)"
      entryPoints:
        - web          # plain HTTP only - no HTTPS redirect
      service: vevor-weather
  services:
    vevor-weather:
      loadBalancer:
        servers:
          # Host gateway of the Home Assistant OS network + the host port
          # configured for this add-on (see the app's Network section).
          - url: "http://172.30.32.1:8098"
```

Adapt the port to the one you configured: the add-on listens on container port `80` and publishes it as a host port (default `8098`).

#### Step 4: Verify

```bash
curl -H 'Host: rtupdate.wunderground.com' http://your-ha-ip/health
# Expected: OK
```

Notes:

- HTTPS for other hostnames can use any ACME server Traefik supports, including an internal CA such as [step-ca](https://smallstep.com/docs/step-ca/): configure `certificatesResolvers.<name>.acme.caServer` in the static file and make the ACME server's root CA trusted by the app (for example via the app option `env_vars` with `SSL_CERT_FILE=/config/<root-ca>.pem`).
- If Home Assistant itself runs behind this proxy under its own hostname, enable **Settings → System → Network → HTTP server → Trust X-Forwarded-For** and add the proxy network (`172.30.32.0/23` for Home Assistant OS apps) under **Trusted proxies**. The driver does not need this: the bridge only accepts the weather upload.
- Traefik's plain HTTP dashboard port (usually `8080`) can be unpublished from the app's **Network** settings if the dashboard should only be reachable through the Home Assistant Ingress.

#### Alternative: Direct Port Mapping

Instead of a reverse proxy you can map port 80 directly to this add-on. This is simple, but port 80 is then blocked for everything else (including Home Assistant's emulated Hue).

```yaml
# Network configuration
ports:
  80/tcp: 80  # Direct mapping instead of the default host port
```

#### Alternative: Nginx Proxy Manager (legacy)

Nginx Proxy Manager still works, but its configuration lives in a database-backed UI (no YAML hot-reload) and it cannot use a custom ACME server. If you already run it: create a proxy host for `rtupdate.wunderground.com` with scheme `http`, forward host `172.30.32.1` and the add-on's host port, and make sure that host does **not** force an HTTPS redirect.

### DNS Setup

The weather station connects to `rtupdate.wunderground.com`. You must redirect this domain to your Home Assistant IP.

#### Using Pi-hole (Recommended)

1. Go to **Local DNS** → **DNS Records**
2. Add record:
   - **Domain**: `rtupdate.wunderground.com`
   - **IP**: Your Home Assistant IP (e.g., `192.168.1.50`)

#### Using AdGuard Home

```yaml
# In AdGuard Home DNS rewrites
- domain: rtupdate.wunderground.com
  answer: 192.168.1.50
```

#### Using Router DNS

Most routers have a "Local DNS" or "DNS Override" feature:

1. Find DNS settings in your router admin
2. Add: `rtupdate.wunderground.com` → `192.168.1.50`

#### Verify DNS Setup

```bash
# Should return your Home Assistant IP
nslookup rtupdate.wunderground.com
```

### Weather Station Configuration

On your VEVOR weather station:

1. Open the weather station app (WS View or similar)
2. Enable **Weather Underground** uploads
3. Enter any Station ID and Key (these are captured but optional)
4. The DNS redirect will route traffic to your local add-on

## Sensors Created

All sensors appear under a single device in Home Assistant:

| Sensor | Device Class | Unit (Metric) | Unit (Imperial) |
|--------|--------------|---------------|-----------------|
| Temperature | `temperature` | °C | °F |
| Humidity | `humidity` | % | % |
| Dew Point | `temperature` | °C | °F |
| Barometric Pressure | `pressure` | hPa | inHg |
| Wind Speed | `wind_speed` | km/h | mph |
| Wind Gust Speed | `wind_speed` | km/h | mph |
| Wind Direction | - | ° | ° |
| Rainfall (hourly) | `precipitation` | mm | in |
| Daily Rainfall | `precipitation` | mm | in |
| UV Index | - | index | index |
| Solar Radiation | `irradiance` | W/m² | W/m² |

### Wind Direction Cardinal Attribute

The Wind Direction sensor includes a `cardinal` attribute with the 16-point compass direction:

```yaml
# Example sensor attributes
state: 225
cardinal: "SW"
measured_on: "2024-01-15T14:30:00+01:00"
```

## Dashboard Examples

### Windrose Card

For wind visualization, install the [Lovelace Windrose Card](https://github.com/aukedejong/lovelace-windrose-card) via HACS:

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

See [vevor-weatherbridge/lovelace-windrose-example.yaml](vevor-weatherbridge/lovelace-windrose-example.yaml) for a complete example.

### Weather Card

```yaml
type: weather-forecast
entity: weather.home  # Your weather entity
show_current: true
show_forecast: false
```

### Sensor Cards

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

## Automation Examples

### High Wind Alert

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

### Rain Detected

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

### No Data Received

1. **Check DNS redirect**:

   ```bash
   nslookup rtupdate.wunderground.com
   # Should return your HA IP
   ```

2. **Check the reverse proxy** (if using):
   - Verify the route matches `Host: rtupdate.wunderground.com` and does **not** redirect to HTTPS
   - Check the proxy's access log for incoming requests

3. **Check add-on logs**:
   - Settings → Add-ons → VEVOR Weather Station Bridge → Log

4. **Verify port is accessible**:

   ```bash
   curl http://your-ha-ip:8098/health
   # Should return "OK" (add-on running plus MQTT connected)
   ```

### MQTT Connection Failed

1. Ensure Mosquitto broker add-on is running
2. Check MQTT credentials if using external broker
3. Restart both Mosquitto and this add-on

### Sensors Not Appearing

1. Verify MQTT integration is configured
2. Check MQTT for discovery messages:
   - Developer Tools → MQTT → Listen to `homeassistant/sensor/#`
3. Wait 1-2 minutes for auto-discovery
4. Restart Home Assistant if needed

## Architecture

```text
┌─────────────────────┐
│   Weather Station   │
│    (VEVOR 7-in-1)   │
└──────────┬──────────┘
           │ HTTP POST to rtupdate.wunderground.com
           ▼
┌─────────────────────┐
│   DNS Redirect      │
│   (Pi-hole/Router)  │
└──────────┬──────────┘
           │ Redirected to Home Assistant IP
           ▼
┌─────────────────────────────────────────────────────┐
│                 Home Assistant                       │
│  ┌───────────────────────────────────────────────┐  │
│  │       Traefik (port 80, Host routing)         │  │
│  └───────────────────┬───────────────────────────┘  │
│                      │ Proxy to host port 8098       │
│  ┌───────────────────▼───────────────────────────┐  │
│  │     VevorWeatherbridge Add-on (port 8099)     │  │
│  └───────────────────┬───────────────────────────┘  │
│                      │ MQTT Publish                  │
│  ┌───────────────────▼───────────────────────────┐  │
│  │          Mosquitto Broker Add-on              │  │
│  └───────────────────┬───────────────────────────┘  │
│                      │ MQTT Discovery                │
│  ┌───────────────────▼───────────────────────────┐  │
│  │          Home Assistant Core                  │  │
│  │          (Sensors & Entities)                 │  │
│  └───────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────┘
           │
           │ Optional: WU Forward
           ▼
┌─────────────────────┐
│  Weather Underground│
│  (rtupdate.wunder..│
│   ground.com)       │
└─────────────────────┘
```

## Related Projects & Links

### Home Assistant Add-ons

- [Mosquitto Broker](https://github.com/home-assistant/addons/tree/master/mosquitto) - MQTT broker for Home Assistant
- [Traefik for Home Assistant OS](https://github.com/boomam/home-assistant-addons) - Reverse proxy with YAML hot-reload and Ingress dashboard

### Visualization

- [Lovelace Windrose Card](https://github.com/aukedejong/lovelace-windrose-card) - Wind direction visualization

### Documentation

- [Home Assistant MQTT Discovery](https://www.home-assistant.io/integrations/mqtt/#mqtt-discovery)
- [Traefik documentation](https://doc.traefik.io/traefik/)
- [Add-on Documentation](vevor-weatherbridge-go/DOCS.md)

## Development

### Project Structure

### Running Tests

### Code Quality

## License

## Acknowledgements

- Original Weather Underground relay script inspiration by [@vlovmx](https://github.com/vlovmx)
- Python rewrite and containerization by C9H13NO3-dev
- Home Assistant Add-on framework by the Home Assistant team
- Community contributions and feedback

---

**Questions or issues?** [Open an issue](https://github.com/lenucksi/VevorWeatherbridge/issues)

## Star History

<a href="https://www.star-history.com/?repos=lenucksi%2FVevorWeatherbridge&type=date&logscale&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=lenucksi/VevorWeatherbridge&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=lenucksi/VevorWeatherbridge&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=lenucksi/VevorWeatherbridge&type=date&legend=top-left" />
 </picture>
</a>
