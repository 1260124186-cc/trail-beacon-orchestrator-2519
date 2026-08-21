package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"testing"
	"time"
)

func TestSignalHistoryKeepsArrivalOrderAfterLatestLookup(t *testing.T) {
	base := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(base.Add(10 * time.Minute))
	beaconService := NewBeaconService(memory, fixed)
	if _, err := beaconService.Register("history-node", "north-loop", 35.1, 139.1); err != nil {
		t.Fatal(err)
	}
	signals := NewSignalService(memory, fixed)
	for _, at := range []time.Time{base.Add(3 * time.Minute), base.Add(1 * time.Minute), base.Add(2 * time.Minute)} {
		if _, err := signals.Ingest("history-node", domain.Signal{RecordedAt: at, Battery: 80, Temperature: 20}); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := memory.LatestSignal("history-node"); !ok {
		t.Fatal("latest signal missing")
	}
	items := memory.ListSignals("history-node")
	if len(items) != 3 {
		t.Fatalf("history len=%d", len(items))
	}
	want := []time.Time{base.Add(3 * time.Minute), base.Add(1 * time.Minute), base.Add(2 * time.Minute)}
	for i, item := range items {
		if !item.RecordedAt.Equal(want[i]) {
			t.Fatalf("arrival order changed at %d: got %v want %v", i, item.RecordedAt, want[i])
		}
	}
}

func TestLatestLookupReturnsNewestSignal(t *testing.T) {
	base := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(base)
	beaconService := NewBeaconService(memory, fixed)
	_, _ = beaconService.Register("latest-node", "north-loop", 35.1, 139.1)
	signals := NewSignalService(memory, fixed)
	_, _ = signals.Ingest("latest-node", domain.Signal{RecordedAt: base.Add(time.Minute), Battery: 80, Temperature: 20})
	_, _ = signals.Ingest("latest-node", domain.Signal{RecordedAt: base.Add(2 * time.Minute), Battery: 80, Temperature: 20})
	got, ok := memory.LatestSignal("latest-node")
	if !ok || !got.RecordedAt.Equal(base.Add(2*time.Minute)) {
		t.Fatalf("latest=%v ok=%v", got.RecordedAt, ok)
	}
}
