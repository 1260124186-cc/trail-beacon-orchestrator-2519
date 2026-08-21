package domain

import (
	"testing"
	"time"
)

func TestBeaconSignalLifecycle(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	b := NewBeacon("demo-beacon", "north-loop", 35.1, 139.1, now)
	if b.EffectiveStatus(now, 15*time.Minute) != StatusStale {
		t.Fatal("new beacon should await its first signal")
	}
	signal := Signal{BeaconID: b.ID, RecordedAt: now.Add(time.Minute), Battery: 80, Temperature: 20}
	b.ApplySignal(signal)
	if b.LastSignalAt == nil || b.LastBattery != 80 {
		t.Fatal("signal not applied")
	}
}
func (b Beacon) IsActive(now time.Time) bool {
	return b.EffectiveStatus(now, 15*time.Minute) == StatusActive
}
func TestFilterMatches(t *testing.T) {
	now := time.Now()
	items := []Beacon{NewBeacon("one", "route", 1, 1, now)}
	got := FilterBeacons(items, BeaconFilter{Route: "route"}, now)
	if len(got) != 1 {
		t.Fatalf("got %d", len(got))
	}
}
