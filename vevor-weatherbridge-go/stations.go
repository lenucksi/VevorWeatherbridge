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
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// silentAfter is how long a station may be quiet before the user is told. It is
// deliberately long: a weather station that misses a few uploads is normal, and
// entities keep their last value in Home Assistant regardless.
const silentAfter = 30 * 24 * time.Hour

// stationState is persisted so the age of the last upload survives a restart.
type stationState struct {
	LastSeen string `json:"last_seen"`
	Notified bool   `json:"notified"`
}

// StationTracker remembers when each station was last heard from.
type StationTracker struct {
	path string
	mu   sync.Mutex
	data map[string]stationState
}

// NewStationTracker loads the persisted state from dir (empty string keeps it
// in memory only, which is what tests use).
func NewStationTracker(dir string) *StationTracker {
	t := &StationTracker{data: make(map[string]stationState)}
	if dir == "" {
		return t
	}
	t.path = filepath.Join(dir, "stations.json")
	if raw, err := os.ReadFile(t.path); err == nil {
		if err := json.Unmarshal(raw, &t.data); err != nil {
			slog.Warn("Ignoring unreadable station state", "path", t.path, "error", err)
		}
	}
	return t
}

// Touch records a successful upload for a station.
func (t *StationTracker) Touch(deviceID string, now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data[deviceID] = stationState{LastSeen: now.UTC().Format(time.RFC3339)}
	t.saveLocked()
}

// LastSeen returns the timestamp of the last upload for a station.
func (t *StationTracker) LastSeen(deviceID string) time.Time {
	t.mu.Lock()
	defer t.mu.Unlock()
	state, ok := t.data[deviceID]
	if !ok {
		return time.Time{}
	}
	seen, err := time.Parse(time.RFC3339, state.LastSeen)
	if err != nil {
		return time.Time{}
	}
	return seen
}

// SilentStations lists stations that have not uploaded for longer than
// silentAfter and have not been reported yet.
func (t *StationTracker) SilentStations(now time.Time) []string {
	t.mu.Lock()
	defer t.mu.Unlock()

	var silent []string
	for id, state := range t.data {
		if state.Notified {
			continue
		}
		seen, err := time.Parse(time.RFC3339, state.LastSeen)
		if err != nil {
			continue
		}
		if now.Sub(seen) > silentAfter {
			silent = append(silent, id)
		}
	}
	return silent
}

// MarkNotified records that the user was told about a silent station, so the
// notification is not repeated on every start.
func (t *StationTracker) MarkNotified(deviceID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	state := t.data[deviceID]
	state.Notified = true
	t.data[deviceID] = state
	t.saveLocked()
}

// saveLocked writes the state file; callers hold the lock.
func (t *StationTracker) saveLocked() {
	if t.path == "" {
		return
	}
	raw, err := json.Marshal(t.data)
	if err != nil {
		slog.Warn("Failed to encode station state", "error", err)
		return
	}
	if err := os.WriteFile(t.path, raw, 0o600); err != nil {
		slog.Warn("Failed to write station state", "path", t.path, "error", err)
	}
}
