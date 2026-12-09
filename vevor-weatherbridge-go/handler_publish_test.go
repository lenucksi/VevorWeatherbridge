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
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakePublisher records what the handler would publish.
type fakePublisher struct {
	availability []string
	configs      map[string][]string
	states       map[string]string
	attrs        map[string]map[string]interface{}
	failOn       string
}

func newFakePublisher() *fakePublisher {
	return &fakePublisher{
		configs: make(map[string][]string),
		states:  make(map[string]string),
		attrs:   make(map[string]map[string]interface{}),
	}
}

func (f *fakePublisher) PublishAvailabilityFor(deviceID string) error {
	if f.failOn == "availability" {
		return errors.New("boom")
	}
	f.availability = append(f.availability, deviceID)
	return nil
}

func (f *fakePublisher) PublishSensorConfigFor(deviceID, _ string, sensor *SensorDefinition) error {
	if f.failOn == "config" {
		return errors.New("boom")
	}
	f.configs[deviceID] = append(f.configs[deviceID], sensor.ID)
	return nil
}

func (f *fakePublisher) PublishSensorStateFor(deviceID, sensorID, value string) error {
	if f.failOn == "state" {
		return errors.New("boom")
	}
	f.states[deviceID+"_"+sensorID] = value
	return nil
}

func (f *fakePublisher) PublishSensorAttributesFor(deviceID, sensorID string, attrs map[string]interface{}) error {
	if f.failOn == "attributes" {
		return errors.New("boom")
	}
	f.attrs[deviceID+"_"+sensorID] = attrs
	return nil
}

func testConfig() *Config {
	tz, _ := time.LoadLocation("Europe/Berlin")
	return &Config{
		DeviceID:           "weather_station",
		DeviceName:         "Weather Station",
		DeviceManufacturer: "VEVOR",
		DeviceModel:        "7-in-1 Weather Station",
		Units:              "metric",
		Timezone:           tz,
	}
}

const fullUpload = "?ID=1234567890&PASSWORD=secret&dateutc=2025-12-1+11%3A15%3A31" +
	"&baromin=29.92&tempf=50&humidity=80&dewptf=44.6&rainin=0.01&dailyrainin=0.02" +
	"&winddir=180&windspeedmph=5&windgustmph=8&UV=1&solarRadiation=120.5"

func TestServeHTTPPublishesEverySensor(t *testing.T) {
	pub := newFakePublisher()
	handler := NewWeatherHandler(testConfig(), pub, nil, NewStationTracker(""))

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php"+fullUpload, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "success" {
		t.Fatalf("response = %d %q, want 200 success", rec.Code, rec.Body.String())
	}

	want := len(SensorDefinitions)
	if got := len(pub.configs["weather_station"]); got != want {
		t.Errorf("published %d configs, want %d", got, want)
	}
	if got := len(pub.states); got != want {
		t.Errorf("published %d states, want %d", got, want)
	}
	if got := len(pub.attrs); got != want {
		t.Errorf("published %d attribute sets, want %d", got, want)
	}
	if len(pub.availability) != 1 || pub.availability[0] != "weather_station" {
		t.Errorf("availability = %v", pub.availability)
	}
}

func TestServeHTTPConvertsValues(t *testing.T) {
	pub := newFakePublisher()
	handler := NewWeatherHandler(testConfig(), pub, nil, NewStationTracker(""))

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php"+fullUpload, nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	cases := map[string]string{
		"weather_station_temperature":         "10.0",
		"weather_station_barometric_pressure": "1013.2",
		"weather_station_wind_speed":          "8.0",
		"weather_station_rainfall":            "0.3",
		"weather_station_humidity":            "80",
	}
	for key, want := range cases {
		if got := pub.states[key]; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestServeHTTPAttributesCarryTimestamps(t *testing.T) {
	pub := newFakePublisher()
	handler := NewWeatherHandler(testConfig(), pub, nil, NewStationTracker(""))

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php"+fullUpload, nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	attrs, ok := pub.attrs["weather_station_temperature"]
	if !ok {
		t.Fatal("temperature attributes missing")
	}
	if got := attrs["measured_on"]; got != "2025-12-01T12:15:31+01:00" {
		t.Errorf("measured_on = %v, want the parsed UTC timestamp in local time", got)
	}
	if _, ok := attrs["last_seen"]; !ok {
		t.Error("last_seen attribute missing")
	}
	if wind := pub.attrs["weather_station_wind_direction"]["cardinal"]; wind != "S" {
		t.Errorf("cardinal = %v, want S for 180 degrees", wind)
	}
}

func TestServeHTTPWithoutDateutcUsesNow(t *testing.T) {
	pub := newFakePublisher()
	handler := NewWeatherHandler(testConfig(), pub, nil, NewStationTracker(""))

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php?tempf=50", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	measured, ok := pub.attrs["weather_station_temperature"]["measured_on"].(string)
	if !ok {
		t.Fatal("measured_on missing")
	}
	if _, err := time.Parse(time.RFC3339, measured); err != nil {
		t.Errorf("measured_on is not RFC3339: %v", measured)
	}
}

func TestServeHTTPBrokenDateutcFallsBackToNow(t *testing.T) {
	pub := newFakePublisher()
	handler := NewWeatherHandler(testConfig(), pub, nil, NewStationTracker(""))

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php?dateutc=not-a-date&tempf=50", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	if _, ok := pub.attrs["weather_station_temperature"]; !ok {
		t.Error("no attributes published for a broken timestamp")
	}
}

func TestServeHTTPSkipsMissingAndInvalidValues(t *testing.T) {
	pub := newFakePublisher()
	handler := NewWeatherHandler(testConfig(), pub, nil, NewStationTracker(""))

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php?humidity=abc&winddir=90", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	if _, ok := pub.states["weather_station_temperature"]; ok {
		t.Error("published a state for a sensor that was not in the upload")
	}
	if _, ok := pub.states["weather_station_humidity"]; ok {
		t.Error("published a state for an unparsable value")
	}
	if got := pub.states["weather_station_wind_direction"]; got != "90" {
		t.Errorf("wind_direction = %q, want 90", got)
	}
}

func TestServeHTTPSurvivesPublishFailures(t *testing.T) {
	for _, stage := range []string{"availability", "config", "state", "attributes"} {
		t.Run(stage, func(t *testing.T) {
			pub := newFakePublisher()
			pub.failOn = stage
			handler := NewWeatherHandler(testConfig(), pub, nil, NewStationTracker(""))

			req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php"+fullUpload, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "success" {
				t.Errorf("a failing publish must still answer success, got %d %q", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestServeHTTPImperialUnits(t *testing.T) {
	cfg := testConfig()
	cfg.Units = "imperial"
	pub := newFakePublisher()
	handler := NewWeatherHandler(cfg, pub, nil, NewStationTracker(""))

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php"+fullUpload, nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	if got := pub.states["weather_station_temperature"]; got != "50.0" {
		t.Errorf("imperial temperature = %q, want 50.0", got)
	}
}
