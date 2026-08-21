package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"testing"
	"time"
)

func TestLateSignalDoesNotMoveCurrentStateBackward(t *testing.T) {
	base := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(base))
	if _, err := beaconService.Register("ordered-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signalService := NewSignalService(memory, clock.NewFixed(base.Add(10*time.Minute)))
	if _, err := signalService.Ingest("ordered-beacon", domain.Signal{RecordedAt: base.Add(9 * time.Minute), Battery: 30, Temperature: 20}); err != nil {
		t.Fatal(err)
	}
	if _, err := signalService.Ingest("ordered-beacon", domain.Signal{RecordedAt: base.Add(2 * time.Minute), Battery: 80, Temperature: 20}); err != nil {
		t.Fatal(err)
	}
	beacon, err := beaconService.Find("ordered-beacon")
	if err != nil {
		t.Fatal(err)
	}
	if !beacon.LastSignalAt.Equal(base.Add(9 * time.Minute)) {
		t.Fatalf("last signal moved backward: %v", beacon.LastSignalAt)
	}
	if beacon.LastBattery != 30 {
		t.Fatalf("latest battery changed: %d", beacon.LastBattery)
	}
	if got := len(memory.ListSignals("ordered-beacon")); got != 2 {
		t.Fatalf("history count=%d", got)
	}
}

func TestSignalHistoryStillKeepsLateReading(t *testing.T) {
	base := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(base))
	if _, err := beaconService.Register("history-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signalService := NewSignalService(memory, clock.NewFixed(base.Add(10*time.Minute)))
	_ = mustIngest(t, signalService, "history-beacon", base.Add(9*time.Minute))
	_ = mustIngest(t, signalService, "history-beacon", base.Add(2*time.Minute))
	if _, ok := memory.LatestSignal("history-beacon"); !ok {
		t.Fatal("missing latest signal")
	}
}

func mustIngest(t *testing.T, service *SignalService, id string, at time.Time) domain.Beacon {
	t.Helper()
	beacon, err := service.Ingest(id, domain.Signal{RecordedAt: at, Battery: 70, Temperature: 20})
	if err != nil {
		t.Fatal(err)
	}
	return beacon
}
