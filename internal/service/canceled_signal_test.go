package service

import (
	"context"
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"testing"
	"time"
)

func TestCanceledSignalRequestDoesNotMutateState(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(now))
	if _, err := beaconService.Register("cancel-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signalService := NewSignalService(memory, clock.NewFixed(now))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := signalService.IngestContext(ctx, "cancel-beacon", domain.Signal{RecordedAt: now, Battery: 60, Temperature: 20})
	if err == nil {
		t.Fatal("canceled request unexpectedly succeeded")
	}
	beacon, _ := beaconService.Find("cancel-beacon")
	if beacon.LastSignalAt != nil || len(memory.ListSignals("cancel-beacon")) != 0 {
		t.Fatalf("canceled request mutated state: %+v", beacon)
	}
}

func TestLiveSignalRequestStillMutatesState(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(now))
	if _, err := beaconService.Register("live-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signalService := NewSignalService(memory, clock.NewFixed(now))
	if _, err := signalService.IngestContext(context.Background(), "live-beacon", domain.Signal{RecordedAt: now, Battery: 60, Temperature: 20}); err != nil {
		t.Fatal(err)
	}
	if len(memory.ListSignals("live-beacon")) != 1 {
		t.Fatal("live request did not persist signal")
	}
}
