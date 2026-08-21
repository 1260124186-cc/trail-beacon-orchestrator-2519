package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"testing"
	"time"
)

func TestRejectedSignalIsNotAddedToHistory(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	beaconService := NewBeaconService(memory, fixed)
	if _, err := beaconService.Register("reject-node", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signals := NewSignalService(memory, fixed)
	_, err := signals.Ingest("reject-node", domain.Signal{RecordedAt: time.Time{}, Battery: 80, Temperature: 20})
	if err == nil {
		t.Fatal("invalid signal unexpectedly accepted")
	}
	if got := len(memory.ListSignals("reject-node")); got != 0 {
		t.Fatalf("rejected signal recorded: %d", got)
	}
}

func TestAcceptedSignalIsAddedToHistory(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	beaconService := NewBeaconService(memory, fixed)
	_, _ = beaconService.Register("accept-node", "north-loop", 35.1, 139.1)
	signals := NewSignalService(memory, fixed)
	if _, err := signals.Ingest("accept-node", domain.Signal{RecordedAt: now, Battery: 80, Temperature: 20}); err != nil {
		t.Fatal(err)
	}
	if got := len(memory.ListSignals("accept-node")); got != 1 {
		t.Fatalf("accepted signal count=%d", got)
	}
}
