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
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPServerHealthReflectsMQTT(t *testing.T) {
	server := newHTTPServer(http.NotFoundHandler(), &MQTTClient{connected: true})
	rec := httptest.NewRecorder()
	server.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "OK" {
		t.Errorf("connected: %d %q", rec.Code, rec.Body.String())
	}

	server = newHTTPServer(http.NotFoundHandler(), &MQTTClient{connected: false})
	rec = httptest.NewRecorder()
	server.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("disconnected: status = %d, want 503", rec.Code)
	}
	if rec.Body.String() != "MQTT disconnected" {
		t.Errorf("disconnected body = %q", rec.Body.String())
	}
}

func TestHTTPServerServesTheStationEndpoint(t *testing.T) {
	var called bool
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		_, _ = w.Write([]byte("success"))
	})

	server := newHTTPServer(handler, &MQTTClient{})
	rec := httptest.NewRecorder()
	server.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php?tempf=50", nil))

	if !called {
		t.Error("the station endpoint was not routed to the handler")
	}
	if rec.Body.String() != "success" {
		t.Errorf("body = %q", rec.Body.String())
	}
}

func TestHTTPServerConfig(t *testing.T) {
	server := newHTTPServer(http.NotFoundHandler(), &MQTTClient{})
	if server.Addr != ":80" {
		t.Errorf("addr = %q", server.Addr)
	}
	if server.ReadTimeout == 0 || server.WriteTimeout == 0 || server.IdleTimeout == 0 {
		t.Error("timeouts must be set")
	}
}
