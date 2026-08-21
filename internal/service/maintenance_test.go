package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/store"
	"testing"
	"time"
)

func TestMaintenanceCompletes(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(now))
	if _, err := beaconService.Register("maint-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	maintenance := NewMaintenanceService(memory, clock.NewFixed(now.Add(time.Minute)))
	finished := make(chan error, 1)
	go func() { _, err := maintenance.Record("maint-beacon", "tightened housing", "ranger"); finished <- err }()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("maintenance update did not complete")
	}
}

func TestMaintenanceStateIsVisible(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(now))
	if _, err := beaconService.Register("visible-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	maintenance := NewMaintenanceService(memory, clock.NewFixed(now.Add(time.Minute)))
	if _, err := maintenance.Record("visible-beacon", "checked cable", "ranger"); err != nil {
		t.Fatal(err)
	}
	beacon, err := beaconService.Find("visible-beacon")
	if err != nil {
		t.Fatal(err)
	}
	if beacon.MaintenanceNote == nil {
		t.Fatal("maintenance note missing")
	}
}
