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

import "testing"

func TestGetSensorByQueryParam(t *testing.T) {
	if got := GetSensorByQueryParam("tempf"); got == nil || got.ID != "temperature" {
		t.Errorf("tempf -> %v, want the temperature sensor", got)
	}
	if got := GetSensorByQueryParam("solarRadiation"); got == nil || got.ID != "solar_radiation" {
		t.Errorf("solarRadiation -> %v", got)
	}
	if got := GetSensorByQueryParam("nope"); got != nil {
		t.Errorf("unknown parameter returned %v, want nil", got)
	}
}

func TestSensorUnits(t *testing.T) {
	sensor := GetSensorByQueryParam("tempf")
	if got := sensor.GetUnit(true); got != "°C" {
		t.Errorf("metric unit = %q", got)
	}
	if got := sensor.GetUnit(false); got != "°F" {
		t.Errorf("imperial unit = %q", got)
	}
}
