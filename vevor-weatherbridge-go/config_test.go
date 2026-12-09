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
	"log/slog"
	"testing"
)

func TestGetEnvHelpers(t *testing.T) {
	t.Setenv("TEST_STRING", "value")
	if got := getEnv("TEST_STRING", "fallback"); got != "value" {
		t.Errorf("getEnv = %q, want value", got)
	}
	if got := getEnv("TEST_UNSET_STRING", "fallback"); got != "fallback" {
		t.Errorf("getEnv default = %q, want fallback", got)
	}

	t.Setenv("TEST_INT", "1884")
	if got := getEnvInt("TEST_INT", 1883); got != 1884 {
		t.Errorf("getEnvInt = %d, want 1884", got)
	}
	t.Setenv("TEST_INT", "not-a-number")
	if got := getEnvInt("TEST_INT", 1883); got != 1883 {
		t.Errorf("getEnvInt with garbage = %d, want the default", got)
	}
	if got := getEnvInt("TEST_UNSET_INT", 42); got != 42 {
		t.Errorf("getEnvInt default = %d, want 42", got)
	}

	for _, value := range []string{"true", "TRUE", "1", "yes"} {
		t.Setenv("TEST_BOOL", value)
		if !getEnvBool("TEST_BOOL", false) {
			t.Errorf("getEnvBool(%q) = false, want true", value)
		}
	}
	t.Setenv("TEST_BOOL", "false")
	if getEnvBool("TEST_BOOL", true) {
		t.Error("getEnvBool(\"false\") = true, want false")
	}
	if !getEnvBool("TEST_UNSET_BOOL", true) {
		t.Error("getEnvBool default = false, want true")
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := map[string]slog.Level{
		"DEBUG":    slog.LevelDebug,
		"debug":    slog.LevelDebug,
		"INFO":     slog.LevelInfo,
		"WARNING":  slog.LevelWarn,
		"warn":     slog.LevelWarn,
		"ERROR":    slog.LevelError,
		"nonsense": slog.LevelInfo,
	}
	for input, want := range tests {
		if got := parseLogLevel(input); got != want {
			t.Errorf("parseLogLevel(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg := LoadConfig()

	if cfg.MQTTHost != "localhost" || cfg.MQTTPort != 1883 {
		t.Errorf("MQTT defaults = %s:%d", cfg.MQTTHost, cfg.MQTTPort)
	}
	if cfg.MQTTPrefix != "homeassistant" {
		t.Errorf("prefix = %q", cfg.MQTTPrefix)
	}
	if cfg.DeviceName == "" || cfg.DeviceID == "" {
		t.Error("device identification is empty")
	}
	if cfg.Units != "metric" || !cfg.IsMetric() {
		t.Errorf("units = %q", cfg.Units)
	}
	if cfg.Timezone == nil {
		t.Error("timezone not resolved")
	}
	if cfg.MultiStation {
		t.Error("multi station must default to off")
	}
	if cfg.AdoptStationID != "" {
		t.Errorf("adopt station default = %q", cfg.AdoptStationID)
	}
}

func TestLoadConfigFromEnvironment(t *testing.T) {
	t.Setenv("DEVICE_ID", "my_station")
	t.Setenv("UNITS", "IMPERIAL")
	t.Setenv("MULTI_STATION", "true")
	t.Setenv("STATION_PASSWORD", "secret")
	t.Setenv("ADOPT_STATION_ID", "  ABC123  ")
	t.Setenv("LOG_LEVEL", "DEBUG")
	t.Setenv("MQTT_PORT", "1884")

	cfg := LoadConfig()

	if cfg.DeviceID != "my_station" {
		t.Errorf("device id = %q", cfg.DeviceID)
	}
	if cfg.Units != "imperial" || cfg.IsMetric() {
		t.Errorf("units = %q, want imperial", cfg.Units)
	}
	if !cfg.MultiStation || cfg.StationPassword != "secret" {
		t.Error("multi station settings not read")
	}
	if cfg.AdoptStationID != "abc123" {
		t.Errorf("adopt station id = %q, want it trimmed and lowercased", cfg.AdoptStationID)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Errorf("log level = %v", cfg.LogLevel)
	}
	if cfg.MQTTPort != 1884 {
		t.Errorf("mqtt port = %d", cfg.MQTTPort)
	}
}

func TestLoadConfigRejectsInvalidUnits(t *testing.T) {
	t.Setenv("UNITS", "furlongs")
	if got := LoadConfig().Units; got != "metric" {
		t.Errorf("units = %q, want the metric fallback", got)
	}
}

func TestLoadConfigFallsBackOnUnknownTimezone(t *testing.T) {
	t.Setenv("TZ", "Nowhere/Atlantis")
	if got := LoadConfig().Timezone; got == nil || got.String() != "UTC" {
		t.Errorf("timezone = %v, want UTC", got)
	}
}

func TestLoadConfigDerivesDeviceIDFromName(t *testing.T) {
	t.Setenv("DEVICE_NAME", "Garden Shed Station")
	if got := LoadConfig().DeviceID; got != "garden_shed_station" {
		t.Errorf("derived device id = %q", got)
	}
}
