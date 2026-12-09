// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2025 Lenucksi
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// parseTimestamp parses timestamps with flexible format support.
// Handles non-zero-padded dates (e.g., "2025-12-1 11:15:31") and standard formats.
func parseTimestamp(timestamp string) (time.Time, error) {
	// Try multiple layouts in order of likelihood
	layouts := []string{
		"2006-1-2 15:04:05",   // Non-padded month/day (e.g., "2025-12-1 11:15:31")
		"2006-01-02 15:04:05", // Zero-padded standard format
		"2006-1-2 15:4:5",     // All components non-padded
	}

	var lastErr error
	for _, layout := range layouts {
		if t, err := time.Parse(layout, timestamp); err == nil {
			return t, nil
		} else {
			lastErr = err
		}
	}
	return time.Time{}, lastErr
}

// publisher is the subset of the MQTT client the handler needs. Keeping it
// narrow lets the request path be tested without a broker.
type publisher interface {
	PublishAvailabilityFor(deviceID string) error
	PublishSensorConfigFor(deviceID, deviceName string, sensor *SensorDefinition) error
	PublishSensorStateFor(deviceID, sensorID, value string) error
	PublishSensorAttributesFor(deviceID, sensorID string, attrs map[string]interface{}) error
}

// WeatherHandler handles incoming weather station data.
type WeatherHandler struct {
	cfg      *Config
	mqtt     publisher
	wu       *WUForwarder
	stations *StationTracker
}

// NewWeatherHandler creates a new weather handler.
func NewWeatherHandler(cfg *Config, mqtt publisher, wu *WUForwarder, stations *StationTracker) *WeatherHandler {
	return &WeatherHandler{
		cfg:      cfg,
		mqtt:     mqtt,
		wu:       wu,
		stations: stations,
	}
}

// stationDevice resolves which Home Assistant device an upload belongs to.
//
// In single-station mode (the default) every upload maps to the configured
// device, so existing installations keep their entity ids and history. In
// multi-station mode the upload's `ID` parameter names the station; uploads
// without an ID still land on the configured device. When a station password
// is configured, uploads with a different password are ignored.
func (h *WeatherHandler) stationDevice(query url.Values) (deviceID, deviceName string, accepted bool) {
	if !h.cfg.MultiStation {
		return h.cfg.DeviceID, h.cfg.DeviceName, true
	}

	if h.cfg.StationPassword != "" && query.Get("PASSWORD") != h.cfg.StationPassword {
		return "", "", false
	}

	id := slugifyStationID(query.Get("ID"))
	if id == "" {
		return h.cfg.DeviceID, h.cfg.DeviceName, true
	}
	// The adopted station keeps the existing device and therefore the existing
	// unique ids, so its history and entity ids survive enabling multi mode.
	if h.cfg.AdoptStationID != "" && id == h.cfg.AdoptStationID {
		return h.cfg.DeviceID, h.cfg.DeviceName, true
	}
	return id, fmt.Sprintf("%s (%s)", h.cfg.DeviceName, id), true
}

// slugifyStationID turns a Weather Underground station id into a MQTT-safe
// device id. Empty input yields an empty string (the caller falls back).
func slugifyStationID(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '_' || r == '-' || r == '.':
			b.WriteRune('_')
		}
	}
	return strings.Trim(b.String(), "_")
}

// ServeHTTP handles the weather station update endpoint.
func (h *WeatherHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slog.Debug("Received weather update request", "path", r.URL.Path, "query", r.URL.RawQuery)

	query := r.URL.Query()

	deviceID, deviceName, accepted := h.stationDevice(query)
	if !accepted {
		// Unknown uploader: acknowledge so the station keeps its schedule, but
		// publish nothing and never log the password value.
		slog.Warn("Ignoring upload from station with unexpected password", "station", query.Get("ID"))
		_, _ = w.Write([]byte("success"))
		return
	}

	var measuredTime string
	if dateutc := query.Get("dateutc"); dateutc != "" {
		parsedTime, err := parseTimestamp(dateutc)
		if err == nil {
			localTime := parsedTime.In(h.cfg.Timezone)
			measuredTime = localTime.Format(time.RFC3339)
		} else {
			slog.Warn("Failed to parse dateutc", "value", dateutc, "error", err)
			measuredTime = time.Now().In(h.cfg.Timezone).Format(time.RFC3339)
		}
	} else {
		measuredTime = time.Now().In(h.cfg.Timezone).Format(time.RFC3339)
	}

	if h.stations != nil {
		h.stations.Touch(deviceID, time.Now())
	}

	publishedCount := h.publishSensors(deviceID, deviceName, query, measuredTime)

	slog.Info("Processed weather update", "sensors_published", publishedCount, "device", deviceID)

	// Forward to Weather Underground if enabled
	if h.cfg.WUForward && h.wu != nil {
		go h.wu.Forward(r.URL.Query())
	}

	// Always return success to the weather station
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprint(w, "success")
}

// publishSensors publishes discovery config, state and attributes for every
// sensor present in the upload and returns how many were published.
func (h *WeatherHandler) publishSensors(deviceID, deviceName string, query url.Values, measuredTime string) int {
	// A station device only becomes visible in Home Assistant when its
	// availability topic carries a value; publish it once per upload.
	if err := h.mqtt.PublishAvailabilityFor(deviceID); err != nil {
		slog.Error("Failed to publish availability", "device", deviceID, "error", err)
	}

	publishedCount := 0
	for _, sensor := range SensorDefinitions {
		rawValue := query.Get(sensor.QueryParam)
		if rawValue == "" {
			continue
		}

		value, err := strconv.ParseFloat(rawValue, 64)
		if err != nil {
			slog.Warn("Failed to parse sensor value", "sensor", sensor.ID, "value", rawValue, "error", err)
			continue
		}

		stateValue := h.formatValue(&sensor, h.convertValue(&sensor, value))

		if err := h.mqtt.PublishSensorConfigFor(deviceID, deviceName, &sensor); err != nil {
			slog.Error("Failed to publish sensor config", "sensor", sensor.ID, "error", err)
			continue
		}
		if err := h.mqtt.PublishSensorStateFor(deviceID, sensor.ID, stateValue); err != nil {
			slog.Error("Failed to publish sensor state", "sensor", sensor.ID, "error", err)
			continue
		}

		attrs := map[string]interface{}{"measured_on": measuredTime}
		if h.stations != nil {
			attrs["last_seen"] = h.stations.LastSeen(deviceID).Format(time.RFC3339)
		}
		if sensor.ID == "wind_direction" {
			attrs["cardinal"] = DegreesToCardinal(value)
		}
		if err := h.mqtt.PublishSensorAttributesFor(deviceID, sensor.ID, attrs); err != nil {
			slog.Error("Failed to publish sensor attributes", "sensor", sensor.ID, "error", err)
			continue
		}

		publishedCount++
		slog.Debug("Published sensor data", "sensor", sensor.ID, "value", stateValue)
	}
	return publishedCount
}

// convertValue applies unit conversion based on sensor type and configured units.
func (h *WeatherHandler) convertValue(sensor *SensorDefinition, value float64) float64 {
	if h.cfg.IsMetric() {
		switch sensor.QueryParam {
		case "tempf", "dewptf":
			return FToC(value)
		case "baromin":
			return InHgToHPa(value)
		case "windspeedmph", "windgustmph":
			return MphToKmh(value)
		case "rainin", "dailyrainin":
			return InchToMm(value)
		}
	} else {
		// Imperial: just round appropriately
		switch sensor.QueryParam {
		case "tempf", "dewptf", "baromin", "windspeedmph", "windgustmph":
			return roundTo(value, 1)
		case "rainin", "dailyrainin":
			return roundTo(value, 2)
		}
	}
	return value
}

// formatValue formats the value as a string for MQTT publishing.
func (h *WeatherHandler) formatValue(sensor *SensorDefinition, value float64) string {
	switch sensor.QueryParam {
	case "humidity", "UV", "winddir":
		// These are integers or have no decimals
		if math.IsNaN(value) {
			return ""
		}
		return strconv.FormatFloat(value, 'f', -1, 64)
	case "rainin", "dailyrainin":
		if !h.cfg.IsMetric() {
			// Imperial rain uses 2 decimal places
			return strconv.FormatFloat(value, 'f', 2, 64)
		}
		return strconv.FormatFloat(value, 'f', 1, 64)
	default:
		// Default to 1 decimal place
		return strconv.FormatFloat(value, 'f', 1, 64)
	}
}
