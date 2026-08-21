package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"sync"
	"testing"
	"time"
)

func TestConcurrentSignalIngestion(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(now))
	if _, err := beaconService.Register("race-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signalService := NewSignalService(memory, clock.NewFixed(now.Add(time.Minute)))
	var group sync.WaitGroup
	for i := 0; i < 12; i++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			_, err := signalService.Ingest("race-beacon", domain.Signal{RecordedAt: now.Add(time.Duration(index+1) * time.Second), Battery: 80, Temperature: 20})
			if err != nil {
				t.Errorf("signal %d: %v", index, err)
			}
		}(i)
	}
	group.Wait()
}

func TestSignalIngestionUpdatesRisk(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(now))
	if _, err := beaconService.Register("risk-beacon", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signalService := NewSignalService(memory, clock.NewFixed(now.Add(time.Minute)))
	if _, err := signalService.Ingest("risk-beacon", domain.Signal{RecordedAt: now, Battery: 12, Temperature: 20}); err != nil {
		t.Fatal(err)
	}
	beacon, err := beaconService.Find("risk-beacon")
	if err != nil {
		t.Fatal(err)
	}
	if beacon.Risk != domain.RiskAttention {
		t.Fatalf("risk = %s", beacon.Risk)
	}
}
