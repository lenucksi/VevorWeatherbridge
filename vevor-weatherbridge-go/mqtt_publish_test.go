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
	"encoding/json"
	"errors"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type fakeToken struct {
	err error
}

func (t fakeToken) Wait() bool                     { return true }
func (t fakeToken) WaitTimeout(time.Duration) bool { return true }
func (t fakeToken) Done() <-chan struct{}          { return closedChan() }
func (t fakeToken) Error() error                   { return t.err }

func closedChan() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

type published struct {
	topic    string
	payload  interface{}
	qos      byte
	retained bool
}

type fakeBroker struct {
	messages     []published
	err          error
	connectErr   error
	disconnected uint
}

func (f *fakeBroker) Connect() mqtt.Token {
	return fakeToken{err: f.connectErr}
}

func (f *fakeBroker) Disconnect(quiesce uint) {
	f.disconnected = quiesce
}

func (f *fakeBroker) Publish(topic string, qos byte, retained bool, payload interface{}) mqtt.Token {
	f.messages = append(f.messages, published{topic: topic, payload: payload, qos: qos, retained: retained})
	return fakeToken{err: f.err}
}

func newTestClient() (*MQTTClient, *fakeBroker) {
	broker := &fakeBroker{}
	cfg := &Config{MQTTPrefix: "homeassistant", DeviceID: "weather_station", DeviceName: "Weather Station", Units: "metric"}
	return &MQTTClient{cfg: cfg, client: broker}, broker
}

func TestPublishSensorConfigFor(t *testing.T) {
	m, broker := newTestClient()
	sensor := GetSensorByQueryParam("tempf")

	if err := m.PublishSensorConfigFor("1234567890", "Weather Station (1234567890)", sensor); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(broker.messages) != 1 {
		t.Fatalf("published %d messages, want 1", len(broker.messages))
	}

	msg := broker.messages[0]
	if msg.topic != "homeassistant/sensor/1234567890_temperature/config" {
		t.Errorf("topic = %q", msg.topic)
	}
	if !msg.retained {
		t.Error("discovery config must be retained")
	}

	var payload DiscoveryPayload
	if err := json.Unmarshal(msg.payload.([]byte), &payload); err != nil {
		t.Fatalf("payload is not valid JSON: %v", err)
	}
	if payload.UniqueID != "1234567890_temperature" {
		t.Errorf("unique_id = %q", payload.UniqueID)
	}
	if got := payload.Device.Identifiers[0]; got != "1234567890" {
		t.Errorf("device identifier = %q", got)
	}
	if !payload.HasEntityName {
		t.Error("has_entity_name must be set so entity ids do not repeat the device name")
	}
	if payload.StateTopic != "homeassistant/sensor/1234567890_temperature/state" {
		t.Errorf("state_topic = %q", payload.StateTopic)
	}
	if payload.AvailabilityTopic != "homeassistant/sensor/1234567890/availability" {
		t.Errorf("availability_topic = %q", payload.AvailabilityTopic)
	}
}

func TestPublishSensorConfigUsesConfiguredDevice(t *testing.T) {
	m, broker := newTestClient()
	if err := m.PublishSensorConfig(GetSensorByQueryParam("tempf")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := broker.messages[0].topic; got != "homeassistant/sensor/weather_station_temperature/config" {
		t.Errorf("topic = %q", got)
	}
}

func TestPublishSensorStateAndAttributes(t *testing.T) {
	m, broker := newTestClient()

	if err := m.PublishSensorStateFor("abc", "temperature", "10.0"); err != nil {
		t.Fatalf("state: %v", err)
	}
	err := m.PublishSensorAttributesFor("abc", "temperature", map[string]interface{}{"measured_on": "2025-12-01T12:15:31+01:00"})
	if err != nil {
		t.Fatalf("attributes: %v", err)
	}

	if len(broker.messages) != 2 {
		t.Fatalf("published %d messages, want 2", len(broker.messages))
	}
	if got := broker.messages[0].payload; got != "10.0" {
		t.Errorf("state payload = %v", got)
	}
	if got := broker.messages[1].topic; got != "homeassistant/sensor/abc_temperature/attributes" {
		t.Errorf("attributes topic = %q", got)
	}
}

func TestPublishSensorStateForWrapsBrokerError(t *testing.T) {
	m, broker := newTestClient()
	broker.err = errors.New("broker down")

	if err := m.PublishSensorStateFor("abc", "temperature", "1"); err == nil {
		t.Error("expected an error when the broker rejects the publish")
	}
}

func TestPublishAvailabilityFor(t *testing.T) {
	m, broker := newTestClient()

	if err := m.PublishAvailabilityFor("abc"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := broker.messages[0].topic; got != "homeassistant/sensor/abc/availability" {
		t.Errorf("topic = %q", got)
	}
	if got := broker.messages[0].payload; got != "online" {
		t.Errorf("payload = %v", got)
	}
}

func TestPublishAvailabilityError(t *testing.T) {
	m, broker := newTestClient()
	broker.err = errors.New("nope")

	if err := m.PublishAvailabilityFor("abc"); err == nil {
		t.Error("expected an error")
	}
}

func TestBuildClientOptions(t *testing.T) {
	cfg := &Config{
		MQTTHost:     "broker.local",
		MQTTPort:     1884,
		MQTTUser:     "user",
		MQTTPassword: "pass",
		DeviceID:     "weather_station",
		MQTTPrefix:   "homeassistant",
	}
	m := &MQTTClient{cfg: cfg}

	opts := m.buildClientOptions()

	if len(opts.Servers) == 0 || opts.Servers[0].String() != "tcp://broker.local:1884" {
		t.Errorf("servers = %v", opts.Servers)
	}
	if opts.ClientID != "vevor-weatherbridge-weather_station" {
		t.Errorf("client id = %q", opts.ClientID)
	}
	if opts.Username != "user" || opts.Password != "pass" {
		t.Errorf("credentials = %q/%q", opts.Username, opts.Password)
	}
	if opts.WillTopic != "homeassistant/sensor/weather_station/availability" {
		t.Errorf("will topic = %q", opts.WillTopic)
	}
	if string(opts.WillPayload) != "offline" {
		t.Errorf("will payload = %q", opts.WillPayload)
	}
	if !opts.WillRetained {
		t.Error("the last will must be retained")
	}
	if opts.AutoReconnect != true || opts.ConnectRetry != true {
		t.Error("reconnect handling not configured")
	}
}

func TestBuildClientOptionsWithoutCredentials(t *testing.T) {
	m := &MQTTClient{cfg: &Config{MQTTHost: "broker", MQTTPort: 1883, DeviceID: "d", MQTTPrefix: "p"}}
	if opts := m.buildClientOptions(); opts.Username != "" || opts.Password != "" {
		t.Errorf("credentials set although none configured: %q/%q", opts.Username, opts.Password)
	}
}

func TestConnectSucceeds(t *testing.T) {
	broker := &fakeBroker{}
	m := &MQTTClient{cfg: &Config{}}

	got, err := m.connect(broker)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != m || m.client != broker {
		t.Error("client not attached")
	}
}

func TestConnectReportsFailure(t *testing.T) {
	broker := &fakeBroker{connectErr: errors.New("refused")}
	m := &MQTTClient{cfg: &Config{}}

	if _, err := m.connect(broker); err == nil {
		t.Error("expected an error when the broker refuses the connection")
	}
}

func TestOnConnectPublishesOnline(t *testing.T) {
	m, broker := newTestClient()
	m.onConnect(nil)

	if !m.IsConnected() {
		t.Error("IsConnected() = false after onConnect")
	}
	if len(broker.messages) == 0 {
		t.Fatal("no availability published")
	}
	if got := broker.messages[0].payload; got != "online" {
		t.Errorf("payload = %v, want online", got)
	}
}

func TestOnConnectionLostMarksDisconnected(t *testing.T) {
	m, _ := newTestClient()
	m.connected = true

	m.onConnectionLost(nil, errors.New("broker gone"))

	if m.IsConnected() {
		t.Error("IsConnected() = true after a lost connection")
	}
}

func TestClosePublishesOfflineAndDisconnects(t *testing.T) {
	m, broker := newTestClient()
	m.Close()

	found := false
	for _, msg := range broker.messages {
		if msg.payload == "offline" {
			found = true
		}
	}
	if !found {
		t.Error("close did not publish an offline status")
	}
	if broker.disconnected != 1000 {
		t.Errorf("disconnect quiesce = %d, want 1000", broker.disconnected)
	}
}
