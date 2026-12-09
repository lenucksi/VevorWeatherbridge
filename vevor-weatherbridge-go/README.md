# VEVOR Weather Station Bridge

Catches the Weather Underground upload your 7-in-1 weather station already
sends, and publishes it to Home Assistant over MQTT discovery — no extra
hardware, no cloud round-trip.

[![Open your Home Assistant instance and show the add app repository dialog with a specific repository URL pre-filled.](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?url=https%3A%2F%2Fgithub.com%2Flenucksi%2FVevorWeatherbridge)

_Click the button: your Home Assistant opens the dialog to add this repository,
with the URL already filled in._

Works with the OEM hardware sold under many brand names (VEVOR, YOUTONG and
others): the station speaks the same Weather Underground protocol regardless of
the label on the box. Details: [Hardware & compatibility](https://github.com/lenucksi/VevorWeatherbridge/blob/main/docs/hardware.md).

## How it works

1. Your station uploads to `rtupdate.wunderground.com` over plain HTTP.
2. A DNS redirect on your router sends that name to Home Assistant.
3. A reverse proxy on port 80 (for example Traefik) forwards the request to this
   app on its host port.
4. The app parses the 11 fields the station sends, converts them to your unit
   system and publishes them as MQTT discovery sensors.

## Before you start

- An MQTT broker. The Mosquitto app is detected automatically; any other broker
  works with the manual settings.
- **A DNS redirect** for `rtupdate.wunderground.com` to your Home Assistant IP.
  Without it the station never reaches this app.

## Configuration

Everything is configured on the app page: device name, units, timezone, MQTT
broker, optional forwarding to the real Weather Underground, and multi-station
mode. Each option is documented in the **Documentation** tab and in
[DOCS.md](DOCS.md).

Multi-station mode gives every uploader its own device, keyed by the station ID
it sends; `adopt_station_id` names the station that keeps an existing device and
its history when you switch it on.

## Support

Best effort, no SLA, no backports. See [SECURITY.md](https://github.com/lenucksi/VevorWeatherbridge/blob/main/.github/SECURITY.md).
Questions and bugs: [issues](https://github.com/lenucksi/VevorWeatherbridge/issues).
