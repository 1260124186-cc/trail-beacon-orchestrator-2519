package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"testing"
	"time"
)

func TestSilencedBeaconRejectDoesNotChangeState(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	beacons := NewBeaconService(memory, fixed)
	if _, err := beacons.Register("silent-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	if _, err := beacons.Silence("silent-beacon", time.Hour); err != nil {
		t.Fatal(err)
	}
	signals := NewSignalService(memory, clock.NewFixed(now.Add(time.Minute)))
	_, err := signals.Ingest("silent-beacon", domain.Signal{RecordedAt: now, Battery: 80, Temperature: 20})
	if err != domain.ErrBeaconSilenced {
		t.Fatalf("error=%v", err)
	}
	beacon, err := beacons.Find("silent-beacon")
	if err != nil {
		t.Fatal(err)
	}
	if beacon.Status != domain.StatusSilenced {
		t.Fatalf("status=%s", beacon.Status)
	}
	if beacon.LastSignalAt != nil {
		t.Fatal("rejected signal was retained")
	}
}
func TestActiveBeaconStillAcceptsSignal(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	beacons := NewBeaconService(memory, fixed)
	if _, err := beacons.Register("active-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signals := NewSignalService(memory, clock.NewFixed(now.Add(time.Minute)))
	if _, err := signals.Ingest("active-beacon", domain.Signal{RecordedAt: now, Battery: 80, Temperature: 20}); err != nil {
		t.Fatal(err)
	}
}
