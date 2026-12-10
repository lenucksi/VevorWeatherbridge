# Hardware & Compatibility

The add-on intercepts the **Weather Underground (WU) upload protocol**, not a specific brand. The station behind the "VEVOR" label is OEM hardware sold under many names — and every branded variant sends the same WU protocol, so the add-on works with all of them.

## What the hardware actually is

| Fact | Detail |
|---|---|
| OEM manufacturer | Fujian Youtong Industries Co., Ltd. (FCC ID `2AQBD-R53/R56`) |
| Model families (WU firmware) | YT60231 (868 MHz, EU), YT60234 (915 MHz, US), related YT6023x variants |
| Firmware variant (incompatible) | YT60307 / YT60311 and the 8-in-1 pool model run **Tuya / Smart Life** firmware — they cannot send WU uploads at all |
| Outdoor sensor array | 7-in-1: temperature, humidity, rain (tipping bucket), wind speed, wind direction, UV, solar radiation (lux) |
| Pressure | Measured by the **indoor console**, included in the WU upload (`baromin`) |
| Wi-Fi module | Bouffalo Lab BL602; uploads plain HTTP (port 80) to `rtupdate.wunderground.com` |
| Sold as | VEVOR and other rebadged brand names — same hardware, same protocol |

### Names and numbers you will find on the box

The same unit leaves the factory under many labels. Search with any of these:

| Kind | Values |
|---|---|
| Retail brands seen in the wild | **VEVOR**, **YOUTONG** (the manufacturer's own brand) |
| Model numbers (WU firmware) | **YT60231** (868 MHz, EU), **YT60234** (915 MHz, US), other **YT6023x** |
| Model numbers (Tuya firmware, not supported) | **YT60307**, **YT60311**, 8-in-1 pool variant |
| FCC IDs | **2AQBD-R53** (868 MHz sensor), **2AQBD-R56** (915 MHz sensor), **2AQBD-R71** |
| Generic listing names | "7-in-1 wireless weather station", "7-in-1 WiFi weather station", "7.5 in colour display weather station", "solar wireless weather station" |
| Protocol fingerprint | uploads plain HTTP to `rtupdate.wunderground.com` with `ID`, `PASSWORD`, `dateutc`, `baromin`, `tempf`, `humidity`, `dewptf`, `rainin`, `dailyrainin`, `winddir`, `windspeedmph`, `windgustmph`, `UV`, `solarRadiation` |

If your station uploads to Weather Underground, has the seven outdoor sensors
(temperature, humidity, rain, wind speed, wind direction, UV, solar) and the
field list above, it is almost certainly this hardware family — regardless of
the name printed on it. Brand labels are applied by resellers, so the safest
identifiers are the model number and the FCC ID.

Sources: rtl_433 `vevor_7in1.c` (manufacturer, model and FCC IDs), the
manufacturer's product pages, and the captured uploads linked at the end of
this page.

## What works

| Capability | Notes |
|---|---|
| WU upload interception | All 11 fields the station can send are parsed: `tempf`, `humidity`, `dewptf`, `baromin`, `rainin`, `dailyrainin`, `winddir`, `windspeedmph`, `windgustmph`, `UV`, `solarRadiation` |
| Works under any brand | The station sends the identical WU protocol regardless of the label on the box |
| Parallel WU forwarding | `wu_forward` keeps your existing Weather Underground feed alive |
| Station quirks handled | Non-zero-padded `dateutc`, camelCase `solarRadiation`, missing `action=updateraw` — all confirmed by independent captures and handled in the parser |

## Clock display and DST

The station's own clock does not handle daylight saving time: during summer time
the console and the outdoor display run one hour off. That is a firmware bug on
the display side only.

The uploads are unaffected. The station always sends `dateutc` in **UTC**, and
the bridge converts it to the configured `timezone` before publishing, so the
`measured_on` attribute of every sensor is correct all year. If the display shows
14:17 while it is 13:17 locally, the data in Home Assistant is still right.

## Battery status: why it is not in the app

The WU upload carries no battery field, so the bridge cannot publish it — no
matter how the app is configured. The options were evaluated and rejected:

| Path | What it needs | Effort | Why not |
|---|---|---|---|
| rtl_433 + RTL-SDR stick | An SDR receiver on a host with USB access, plus the 868/915 MHz decoder (`vevor_7in1.c` reads `battery_ok`) | medium: ~€30 hardware, a container, a second data path beside MQTT | The app would stop being a pure software bridge, and reception quality depends on placement and the stick |
| Tuya / Smart Life | The station running Tuya firmware (YT60307/60311) | none | Incompatible with the WU firmware this app supports; the two cannot coexist on one device |
| Replacing the firmware | Vendor tooling that does not exist | — | Not possible |
| Leave it out | — | none | Chosen |

Consequence: the app publishes 11 measurements and no battery state. If battery
data matters, a parallel rtl_433 setup is the only route, and it is deliberately
out of scope here.

## What does not work

| Limitation | Why |
|---|---|
| Battery status of the outdoor unit | The hardware reports it over the 868/915 MHz RF link (and via Tuya data point 123), but **the WU upload protocol has no battery field** — not transmittable |
| Indoor temperature / humidity | The console measures both, but the WU firmware does not send them in the upload |
| Soil moisture, lightning, air quality | No such sensors exist in this hardware family |
| Station web UI in normal operation | The configuration web UI only exists in **AP mode** (hold BARO/− for 3 s → connect to SSID `WWS-XXXXXX` → `<http://192.168.1.1>`). In normal operation the station runs no server — confirmed by a full TCP/UDP port scan |
| Tuya / Smart Life app | Officially incompatible with the WU firmware (VEVOR's own product Q&A) |
| Multiple uploaders | Not supported yet — data from multiple WU uploaders mixes ([#96](https://github.com/lenucksi/VevorWeatherbridge/issues/96)) |

## Sources

- [rtl_433 `vevor_7in1.c` decoder (Protocol 263)](https://github.com/merbanan/rtl_433/blob/master/src/devices/vevor_7in1.c) — names YT60231/YT60234 explicitly
- [rtl_433 issue #3020](https://github.com/merbanan/rtl_433/issues/3020) · [#3591](https://github.com/merbanan/rtl_433/issues/3591) — RF protocol details, battery flag
- [VEVOR 7-in-1 product page](https://www.vevor.com/weather-station-c_12074/vevor-7-in-1-wi-fi-weather-station-7-5-in-color-display-home-weather-station-indoor-outdoor-with-solar-wireless-outdoor-sensor-alarm-alerts-for-temperature-humidity-wind-speed-direction-rain-p_010918829979) and [8-in-1 pool variant](https://www.vevor.com/weather-station-c_12074/vevor-7-in-1-wi-fi-weather-station-7-5-in-display-wireless-outdoor-sensor-pool-p_010721292471) — sensor lists, Tuya-vs-WU firmware Q&A
- [YT60234 manual (manualslib)](https://manualslib.com/manual/3607829/Vevor-Yt60234.html) — AP-mode web UI
- [ZazoLabs: VEVOR 7-in-1 data capture](https://blog.zazolabs.com/vevor-7-in-1-weather-station-send-data-to-windy-and-home-assistant) — full WU request capture (byte-identical field set), DST bug in `dateutc`
- [madebymikal: VEVOR with rtl_433 + MQTT](https://www.madebymikal.com/getting-vevor-7in1-weather-stations-working-with-rtl_433-mqtt-and-home-assistant) — RF-level analysis
- [andylittle.net: isolated station analysis](https://andylittle.net/blog/2026/weewx-interceptor-isolated-weather-station) — BL602 module, HTTP-only uploads, no HTTPS
- [Official PWS upload protocol](https://support.weather.com/s/article/PWS-Upload-Protocol) — WU protocol reference
- [lasdou/vevor-yt60311](https://github.com/lasdou/vevor-yt60311) — Tuya firmware variant (battery data point)

<!-- verify: docs-only pull request resolves the required checks -->
