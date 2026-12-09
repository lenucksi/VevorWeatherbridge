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
	"testing"
	"time"
)

func TestStationTrackerRecordsLastSeen(t *testing.T) {
	tracker := NewStationTracker("")
	now := time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)

	tracker.Touch("1234567890", now)

	if got := tracker.LastSeen("1234567890"); !got.Equal(now) {
		t.Errorf("LastSeen = %v, want %v", got, now)
	}
	if got := tracker.LastSeen("unknown"); !got.IsZero() {
		t.Errorf("LastSeen for unknown station = %v, want zero", got)
	}
}

func TestStationTrackerReportsOnlyLongSilence(t *testing.T) {
	tracker := NewStationTracker("")
	seen := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		silence time.Duration
		want    int
	}{
		{"a few minutes", 5 * time.Minute, 0},
		{"just under the threshold", silentAfter - time.Hour, 0},
		{"just over the threshold", silentAfter + time.Hour, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tracker.Touch("station-a", seen)
			got := tracker.SilentStations(seen.Add(tt.silence))
			if len(got) != tt.want {
				t.Errorf("SilentStations = %v, want %d entries", got, tt.want)
			}
		})
	}
}

func TestStationTrackerNotifiesOnce(t *testing.T) {
	tracker := NewStationTracker("")
	seen := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := seen.Add(silentAfter + time.Hour)

	tracker.Touch("station-a", seen)

	if got := tracker.SilentStations(now); len(got) != 1 {
		t.Fatalf("expected one silent station, got %v", got)
	}

	tracker.MarkNotified("station-a")

	if got := tracker.SilentStations(now); len(got) != 0 {
		t.Errorf("station was reported again: %v", got)
	}

	// A fresh upload clears the reported flag so a later silence is noticed.
	tracker.Touch("station-a", now)
	if got := tracker.SilentStations(now.Add(silentAfter + time.Hour)); len(got) != 1 {
		t.Errorf("expected the station to be reportable again, got %v", got)
	}
}

func TestStationTrackerPersistsAcrossInstances(t *testing.T) {
	dir := t.TempDir()
	seen := time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)

	first := NewStationTracker(dir)
	first.Touch("station-a", seen)

	second := NewStationTracker(dir)
	if got := second.LastSeen("station-a"); !got.Equal(seen) {
		t.Errorf("reloaded LastSeen = %v, want %v", got, seen)
	}
}
