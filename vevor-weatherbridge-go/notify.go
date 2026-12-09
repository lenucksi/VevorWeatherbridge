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
	"net/http"
	"os"
	"strings"
	"time"
)

// supervisorNotifyAPI is the fixed, documented Supervisor proxy for core API
// calls; there is no environment variable for it.
//
// aislop-ignore-next-line ai-slop/hardcoded-url -- fixed Supervisor endpoint
const supervisorNotifyAPI = "http://supervisor/core/api/services/persistent_notification/create"

// notifySilentStation tells the user that a station has not reported for a
// long time. An app cannot create a repair issue (that is reserved for
// integrations inside Home Assistant core), so this uses a persistent
// notification instead, which needs homeassistant_api in config.yaml.
func notifySilentStation(deviceID string, lastSeen time.Time) error {
	token := os.Getenv("SUPERVISOR_TOKEN")
	if token == "" {
		return fmt.Errorf("SUPERVISOR_TOKEN is not set")
	}

	body := fmt.Sprintf(`{"title":"Weather station silent","message":"The station %q last uploaded %s. Its entities keep the last received values. Check the station or delete the device if it is gone.","notification_id":"vevor_weatherbridge_silent_%s"}`,
		deviceID, lastSeen.Format(time.RFC3339), deviceID)

	req, err := http.NewRequest(http.MethodPost, supervisorNotifyAPI, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return nil
}

// reportSilentStations notifies once per station that went quiet.
func reportSilentStations(tracker *StationTracker, now time.Time) {
	for _, id := range tracker.SilentStations(now) {
		lastSeen := tracker.LastSeen(id)
		if err := notifySilentStation(id, lastSeen); err != nil {
			slog.Warn("Could not create a notification for a silent station", "station", id, "error", err)
			continue
		}
		tracker.MarkNotified(id)
		slog.Info("Reported silent station", "station", id, "last_seen", lastSeen.Format(time.RFC3339))
	}
}
