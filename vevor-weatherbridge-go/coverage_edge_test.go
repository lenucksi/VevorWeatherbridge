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
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// timeoutToken never succeeds, which is how a dead broker looks.
type timeoutToken struct{ fakeToken }

func (timeoutToken) Wait() bool                     { return false }
func (timeoutToken) WaitTimeout(time.Duration) bool { return false }

type timeoutBroker struct{ *fakeBroker }

func (timeoutBroker) Publish(string, byte, bool, interface{}) mqtt.Token { return timeoutToken{} }

func TestServeHTTPForwardsToWeatherUnderground(t *testing.T) {
	rt := &fakeRoundTripper{}
	cfg := testConfig()
	cfg.WUForward = true
	cfg.WUUsername = "mystation"
	cfg.WUPassword = "secret"

	handler := NewWeatherHandler(cfg, newFakePublisher(), &WUForwarder{
		cfg:      cfg,
		client:   &http.Client{Transport: rt},
		resolver: fakeResolver{ips: []net.IP{net.ParseIP("203.0.113.7")}},
	}, NewStationTracker(""))

	req := httptest.NewRequest("GET", "/weatherstation/updateweatherstation.php?tempf=50", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	// The forward runs in a goroutine; give it a moment to reach the transport.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && rt.lastReq == nil {
		time.Sleep(10 * time.Millisecond)
	}
	if rt.lastReq == nil {
		t.Fatal("the upload was not forwarded to Weather Underground")
	}
	if got := rt.lastReq.URL.Query().Get("ID"); got != "mystation" {
		t.Errorf("forwarded ID = %q", got)
	}
}

func TestFormatValueRejectsNaN(t *testing.T) {
	handler := &WeatherHandler{cfg: testConfig()}

	for _, param := range []string{"humidity", "UV", "winddir"} {
		sensor := GetSensorByQueryParam(param)
		if got := handler.formatValue(sensor, math.NaN()); got != "" {
			t.Errorf("formatValue(%s, NaN) = %q, want empty", param, got)
		}
	}
}

func TestCloseHandlesUnresponsiveBroker(t *testing.T) {
	broker := timeoutBroker{fakeBroker: &fakeBroker{}}
	m := &MQTTClient{cfg: &Config{MQTTPrefix: "homeassistant", DeviceID: "d"}, client: broker}

	m.Close() // must not block on a broker that never acknowledges

	if broker.disconnected != 1000 {
		t.Errorf("disconnect quiesce = %d, want 1000", broker.disconnected)
	}
}

func TestNewMQTTClientWithUnreachableBroker(t *testing.T) {
	cfg := &Config{MQTTHost: "127.0.0.1", MQTTPort: 1, DeviceID: "d", MQTTPrefix: "p"}

	// Port 1 refuses connections; the client must return an error or a client
	// that is merely waiting to reconnect, never hang.
	done := make(chan struct{})
	go func() {
		_, _ = NewMQTTClient(cfg)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("NewMQTTClient blocked on an unreachable broker")
	}
}

func TestStationTrackerHandlesCorruptState(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "stations.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	tracker := NewStationTracker(dir)

	if got := tracker.LastSeen("anything"); !got.IsZero() {
		t.Errorf("LastSeen on corrupt state = %v, want zero", got)
	}
}

func TestStationTrackerIgnoresBrokenTimestamps(t *testing.T) {
	tracker := NewStationTracker("")
	tracker.data["broken"] = stationState{LastSeen: "yesterday"}

	if got := tracker.LastSeen("broken"); !got.IsZero() {
		t.Errorf("LastSeen = %v, want zero for a broken timestamp", got)
	}
	if got := tracker.SilentStations(time.Now()); len(got) != 0 {
		t.Errorf("SilentStations = %v, want nothing for a broken timestamp", got)
	}
}

func TestStationTrackerSurvivesUnwritableState(t *testing.T) {
	// A directory where the state file should be makes the write fail; the
	// tracker must keep working in memory instead of panicking.
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "stations.json"), 0o700); err != nil {
		t.Fatal(err)
	}

	tracker := NewStationTracker(dir)
	now := time.Now().UTC().Truncate(time.Second)
	tracker.Touch("station-a", now)

	if got := tracker.LastSeen("station-a"); !got.Equal(now) {
		t.Errorf("LastSeen = %v, want %v although the state could not be written", got, now)
	}
}

func TestStationTrackerMarkNotifiedOnUnknownStation(t *testing.T) {
	tracker := NewStationTracker("")
	tracker.MarkNotified("unknown")

	if got := tracker.SilentStations(time.Now()); len(got) != 0 {
		t.Errorf("SilentStations = %v", got)
	}
}

func TestForwardHandlesUnbuildableRequest(t *testing.T) {
	forwarder := &WUForwarder{
		cfg:      &Config{},
		client:   &http.Client{Transport: &fakeRoundTripper{}},
		resolver: fakeResolver{ips: []net.IP{net.ParseIP("203.0.113.7")}},
	}

	// A control character in a value makes the URL unparsable.
	forwarder.Forward(url.Values{"ID": {"a\nb"}})
}

func TestPublishSensorConfigIncludesIcon(t *testing.T) {
	m, broker := newTestClient()
	sensor := GetSensorByQueryParam("winddir")

	if err := m.PublishSensorConfigFor("dev", "Device", sensor); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(broker.messages) != 1 {
		t.Fatal("no config published")
	}
	// wind_direction has no device class, so the icon must be carried over.
	if got := string(broker.messages[0].payload.([]byte)); !strings.Contains(got, "mdi:compass-outline") {
		t.Errorf("icon missing from the discovery payload: %s", got)
	}
}

func TestPublishWrappersUseConfiguredDevice(t *testing.T) {
	m, broker := newTestClient()

	if err := m.PublishSensorState("temperature", "10.0"); err != nil {
		t.Fatalf("state: %v", err)
	}
	if err := m.PublishSensorAttributes("temperature", map[string]interface{}{"a": "b"}); err != nil {
		t.Fatalf("attributes: %v", err)
	}

	if got := broker.messages[0].topic; got != "homeassistant/sensor/weather_station_temperature/state" {
		t.Errorf("state topic = %q", got)
	}
	if got := broker.messages[1].topic; got != "homeassistant/sensor/weather_station_temperature/attributes" {
		t.Errorf("attributes topic = %q", got)
	}
}

func TestPublishConfigWrapsBrokerError(t *testing.T) {
	m, broker := newTestClient()
	broker.err = errors.New("broker down")

	if err := m.PublishSensorConfigFor("dev", "Device", GetSensorByQueryParam("tempf")); err == nil {
		t.Error("expected an error when the broker rejects the config")
	}
}

func TestPublishAttributesWrapsBrokerError(t *testing.T) {
	m, broker := newTestClient()
	broker.err = errors.New("broker down")

	if err := m.PublishSensorAttributesFor("dev", "temperature", map[string]interface{}{"a": "b"}); err == nil {
		t.Error("expected an error when the broker rejects the attributes")
	}
}

func TestOnConnectLogsPublishFailure(t *testing.T) {
	m, broker := newTestClient()
	broker.err = errors.New("broker down")

	m.onConnect(nil) // must not panic when the availability publish fails

	if !m.IsConnected() {
		t.Error("IsConnected() should still be true after a failed publish")
	}
}

func TestCloseHandlesPublishError(t *testing.T) {
	m, broker := newTestClient()
	broker.err = errors.New("broker down")

	m.Close()

	if broker.disconnected != 1000 {
		t.Errorf("disconnect quiesce = %d", broker.disconnected)
	}
}

func TestPublishAttributesRejectsUnmarshallableData(t *testing.T) {
	m, _ := newTestClient()

	// A channel cannot be encoded as JSON; the error must be wrapped, not
	// swallowed, because that would silently drop the measurement timestamp.
	err := m.PublishSensorAttributesFor("dev", "temperature", map[string]interface{}{"bad": make(chan int)})
	if err == nil {
		t.Fatal("expected an error for unmarshallable attributes")
	}
}

func TestBuildWURequestRejectsMalformedIP(t *testing.T) {
	if _, err := buildWURequest("203.0.113.7\nbroken", url.Values{}); err == nil {
		t.Error("expected an error for a malformed host")
	}
}
