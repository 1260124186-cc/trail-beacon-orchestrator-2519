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
	const workers = 24
	var group sync.WaitGroup
	for i := 0; i < workers; i++ {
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

	// 并发上报必须全部落库：每次有效上报都应在历史中出现。
	if got := len(memory.ListSignals("race-beacon")); got != workers {
		t.Errorf("信号丢失: want %d, got %d", workers, got)
	}
	// 最近信号应为时间最晚的那一路上报，健康等级据此保持一致。
	latest, ok := memory.LatestSignal("race-beacon")
	if !ok {
		t.Fatal("缺少最近信号")
	}
	if want := now.Add(time.Duration(workers) * time.Second); !latest.RecordedAt.Equal(want) {
		t.Errorf("最近信号时间不一致: want %v, got %v", want, latest.RecordedAt)
	}
	beacon, err := beaconService.Find("race-beacon")
	if err != nil {
		t.Fatal(err)
	}
	if beacon.LastBattery != 80 || beacon.Risk != domain.RiskNormal {
		t.Errorf("beacon 状态不一致: battery=%d risk=%s", beacon.LastBattery, beacon.Risk)
	}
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

// TestConcurrentMixedWrites 验证同一 beacon 上信号上报与静默/恢复/维护交错并发时，
// 不会触发 map 并发崩溃，且信号历史保持自洽（静默/维护期间的上报会被合理拒收）。
func TestConcurrentMixedWrites(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconService := NewBeaconService(memory, clock.NewFixed(now))
	if _, err := beaconService.Register("mixed-beacon", "south-loop", 35.2, 139.2); err != nil {
		t.Fatal(err)
	}
	signalService := NewSignalService(memory, clock.NewFixed(now.Add(time.Minute)))
	commandService := NewCommandService(memory, clock.NewFixed(now.Add(time.Minute)))
	maintenanceService := NewMaintenanceService(memory, clock.NewFixed(now.Add(time.Minute)))

	const signals = 30
	var group sync.WaitGroup
	for i := 0; i < signals; i++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			_, _ = signalService.Ingest("mixed-beacon", domain.Signal{RecordedAt: now.Add(time.Duration(index) * time.Second), Battery: 70, Temperature: 20})
		}(i)
	}
	group.Add(1)
	go func() {
		defer group.Done()
		_, _ = commandService.ScheduleSilence("mixed-beacon", 10*time.Minute)
	}()
	group.Add(1)
	go func() {
		defer group.Done()
		_, _ = commandService.ResumeBeacon("mixed-beacon")
	}()
	group.Add(1)
	go func() {
		defer group.Done()
		_, _ = maintenanceService.Record("mixed-beacon", "现场正常", "operator-1")
	}()
	group.Wait()

	// 静默/维护期间的上报会被合理拒收，因此落库数应小于等于上报数但大于零。
	got := len(memory.ListSignals("mixed-beacon"))
	if got <= 0 || got > signals {
		t.Errorf("信号落库数异常: got %d (want 0<got<=%d)", got, signals)
	}
}
