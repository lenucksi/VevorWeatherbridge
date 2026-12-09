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
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSlugifyStationID(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"plain id", "1234567890", "1234567890"},
		{"mixed case", "MyStation", "mystation"},
		{"spaces and punctuation", "Garden Station!", "garden_station"},
		{"separators collapse to underscore", "a-b.c_d", "a_b_c_d"},
		{"leading and trailing separators", "-_station_-", "station"},
		{"empty", "", ""},
		{"only separators", " -_. ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := slugifyStationID(tt.input); got != tt.expected {
				t.Errorf("slugifyStationID(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestStationDevice(t *testing.T) {
	base := &Config{
		DeviceID:   "weather_station",
		DeviceName: "Weather Station",
	}

	tests := []struct {
		name         string
		cfg          *Config
		query        url.Values
		wantID       string
		wantName     string
		wantAccepted bool
	}{
		{
			name:         "single-station mode ignores the station id",
			cfg:          base,
			query:        url.Values{"ID": {"1234567890"}},
			wantID:       "weather_station",
			wantName:     "Weather Station",
			wantAccepted: true,
		},
		{
			name:         "single-station mode keeps working without an id",
			cfg:          base,
			query:        url.Values{},
			wantID:       "weather_station",
			wantName:     "Weather Station",
			wantAccepted: true,
		},
		{
			name:         "multi-station uses the id as device id",
			cfg:          &Config{DeviceID: "weather_station", DeviceName: "Weather Station", MultiStation: true},
			query:        url.Values{"ID": {"1234567890"}},
			wantID:       "1234567890",
			wantName:     "Weather Station (1234567890)",
			wantAccepted: true,
		},
		{
			name:         "multi-station normalises the id",
			cfg:          &Config{DeviceID: "weather_station", DeviceName: "Weather Station", MultiStation: true},
			query:        url.Values{"ID": {"Garden Station"}},
			wantID:       "garden_station",
			wantName:     "Weather Station (garden_station)",
			wantAccepted: true,
		},
		{
			name:         "multi-station without id falls back to the default device",
			cfg:          &Config{DeviceID: "weather_station", DeviceName: "Weather Station", MultiStation: true},
			query:        url.Values{},
			wantID:       "weather_station",
			wantName:     "Weather Station",
			wantAccepted: true,
		},
		{
			name:         "adopted station keeps the configured device",
			cfg:          &Config{DeviceID: "weather_station", DeviceName: "Weather Station", MultiStation: true, AdoptStationID: "1234567890"},
			query:        url.Values{"ID": {"1234567890"}},
			wantID:       "weather_station",
			wantName:     "Weather Station",
			wantAccepted: true,
		},
		{
			name:         "other stations still get their own device",
			cfg:          &Config{DeviceID: "weather_station", DeviceName: "Weather Station", MultiStation: true, AdoptStationID: "1234567890"},
			query:        url.Values{"ID": {"999"}},
			wantID:       "999",
			wantName:     "Weather Station (999)",
			wantAccepted: true,
		},
		{
			name:         "password allowlist accepts a matching password",
			cfg:          &Config{DeviceID: "weather_station", DeviceName: "Weather Station", MultiStation: true, StationPassword: "secret"},
			query:        url.Values{"ID": {"1234567890"}, "PASSWORD": {"secret"}},
			wantID:       "1234567890",
			wantName:     "Weather Station (1234567890)",
			wantAccepted: true,
		},
		{
			name:         "password allowlist rejects a different password",
			cfg:          &Config{DeviceID: "weather_station", DeviceName: "Weather Station", MultiStation: true, StationPassword: "secret"},
			query:        url.Values{"ID": {"999"}, "PASSWORD": {"other"}},
			wantAccepted: false,
		},
		{
			name:         "password allowlist rejects a missing password",
			cfg:          &Config{DeviceID: "weather_station", DeviceName: "Weather Station", MultiStation: true, StationPassword: "secret"},
			query:        url.Values{"ID": {"999"}},
			wantAccepted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &WeatherHandler{cfg: tt.cfg}
			gotID, gotName, gotAccepted := handler.stationDevice(tt.query)

			if gotAccepted != tt.wantAccepted {
				t.Fatalf("accepted = %v, want %v", gotAccepted, tt.wantAccepted)
			}
			if !tt.wantAccepted {
				return
			}
			if gotID != tt.wantID {
				t.Errorf("device id = %q, want %q", gotID, tt.wantID)
			}
			if gotName != tt.wantName {
				t.Errorf("device name = %q, want %q", gotName, tt.wantName)
			}
		})
	}
}

func TestServeHTTPRejectedUploadStillAcknowledges(t *testing.T) {
	// A station with the wrong password must not be told about the mismatch:
	// it would otherwise retry or disable its upload schedule.
	handler := &WeatherHandler{
		cfg: &Config{
			DeviceID:        "weather_station",
			DeviceName:      "Weather Station",
			MultiStation:    true,
			StationPassword: "secret",
		},
	}

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php?ID=999&PASSWORD=wrong&tempf=50", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != "success" {
		t.Errorf("body = %q, want %q", body, "success")
	}
}
