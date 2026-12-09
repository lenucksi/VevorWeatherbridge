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
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestNewNotifyRequest(t *testing.T) {
	seen := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	req, err := newNotifyRequest("garden", seen, "token-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := req.Method; got != http.MethodPost {
		t.Errorf("method = %q", got)
	}
	if got := req.URL.String(); got != supervisorNotifyAPI {
		t.Errorf("url = %q", got)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer token-123" {
		t.Errorf("authorization = %q", got)
	}
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("content type = %q", got)
	}

	raw, _ := io.ReadAll(req.Body)
	var payload map[string]string
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
	if payload["notification_id"] != "vevor_weatherbridge_silent_garden" {
		t.Errorf("notification_id = %q", payload["notification_id"])
	}
	if !strings.Contains(payload["message"], "2026-01-02T03:04:05Z") {
		t.Errorf("message lacks the timestamp: %q", payload["message"])
	}
	if !strings.Contains(payload["message"], "garden") {
		t.Errorf("message lacks the station: %q", payload["message"])
	}
}

func TestNotifySilentStationRequiresToken(t *testing.T) {
	t.Setenv("SUPERVISOR_TOKEN", "")
	if err := notifySilentStation("garden", time.Now()); err == nil {
		t.Error("expected an error without a Supervisor token")
	}
}

func TestNotifySilentStationPosts(t *testing.T) {
	t.Setenv("SUPERVISOR_TOKEN", "token")
	rt := &fakeRoundTripper{}
	original := notifyHTTPClient
	notifyHTTPClient = &http.Client{Transport: rt}
	t.Cleanup(func() { notifyHTTPClient = original })

	if err := notifySilentStation("garden", time.Now()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rt.lastReq == nil {
		t.Fatal("no request was sent")
	}
	if got := rt.lastReq.Header.Get("Authorization"); got != "Bearer token" {
		t.Errorf("authorization = %q", got)
	}
}

func TestNotifySilentStationReportsHTTPFailure(t *testing.T) {
	t.Setenv("SUPERVISOR_TOKEN", "token")
	original := notifyHTTPClient
	notifyHTTPClient = &http.Client{Transport: &fakeRoundTripper{status: http.StatusInternalServerError}}
	t.Cleanup(func() { notifyHTTPClient = original })

	if err := notifySilentStation("garden", time.Now()); err == nil {
		t.Error("expected an error for a 500 response")
	}
}

func TestNotifySilentStationReportsTransportFailure(t *testing.T) {
	t.Setenv("SUPERVISOR_TOKEN", "token")
	original := notifyHTTPClient
	notifyHTTPClient = &http.Client{Transport: &fakeRoundTripper{err: errors.New("no route")}}
	t.Cleanup(func() { notifyHTTPClient = original })

	if err := notifySilentStation("garden", time.Now()); err == nil {
		t.Error("expected an error when the request fails")
	}
}

func TestReportSilentStationsNotifiesOnce(t *testing.T) {
	t.Setenv("SUPERVISOR_TOKEN", "token")
	rt := &fakeRoundTripper{}
	original := notifyHTTPClient
	notifyHTTPClient = &http.Client{Transport: rt}
	t.Cleanup(func() { notifyHTTPClient = original })

	tracker := NewStationTracker("")
	seen := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tracker.Touch("old-station", seen)

	reportSilentStations(tracker, seen.Add(40*24*time.Hour))
	if rt.lastReq == nil {
		t.Fatal("no notification was sent for a silent station")
	}
	if len(tracker.SilentStations(seen.Add(40*24*time.Hour))) != 0 {
		t.Error("the station would be reported again")
	}
}

func TestReportSilentStationsStaysQuietOnFailure(t *testing.T) {
	t.Setenv("SUPERVISOR_TOKEN", "token")
	original := notifyHTTPClient
	notifyHTTPClient = &http.Client{Transport: &fakeRoundTripper{status: http.StatusForbidden}}
	t.Cleanup(func() { notifyHTTPClient = original })

	tracker := NewStationTracker("")
	seen := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tracker.Touch("old-station", seen)

	reportSilentStations(tracker, seen.Add(40*24*time.Hour))

	if len(tracker.SilentStations(seen.Add(40*24*time.Hour))) != 1 {
		t.Error("a failed notification must not be marked as reported")
	}
}
