package httpapi

import (
	"bytes"
	"encoding/json"
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/service"
	"example.com/trailbeacon/internal/store"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// TestConcurrentSignalHTTP 验证经真实 HTTP 栈并发上报同一 beacon 时，
// 服务不会因 map 并发访问崩溃，且每次有效上报都安全落库、最近信号一致。
func TestConcurrentSignalHTTP(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	beaconSvc := service.NewBeaconService(memory, clock.NewFixed(now))
	signalSvc := service.NewSignalService(memory, clock.NewFixed(now.Add(time.Minute)))
	routeSvc := service.NewRouteService(memory, clock.NewFixed(now.Add(time.Minute)))
	maintSvc := service.NewMaintenanceService(memory, clock.NewFixed(now.Add(time.Minute)))
	server := httptest.NewServer(NewServer(beaconSvc, signalSvc, routeSvc, maintSvc).Handler())
	defer server.Close()

	register := func() {
		body, _ := json.Marshal(beaconRequest{ID: "node-1", Route: "north-loop", Latitude: 35.1, Longitude: 139.1})
		resp, err := http.Post(server.URL+"/v1/beacons", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	register()

	const workers = 50
	var group sync.WaitGroup
	results := make([]int, workers)
	for i := 0; i < workers; i++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			body, _ := json.Marshal(signalRequest{RecordedAt: now.Add(time.Duration(index+1) * time.Second), Battery: 80, Temperature: 20})
			resp, err := http.Post(server.URL+"/v1/beacons/node-1/signals", "application/json", bytes.NewReader(body))
			if err != nil {
				t.Errorf("post %d: %v", index, err)
				return
			}
			results[index] = resp.StatusCode
			resp.Body.Close()
		}(i)
	}
	group.Wait()

	for i, code := range results {
		if code != http.StatusAccepted {
			t.Errorf("signal %d status=%d want %d", i, code, http.StatusAccepted)
		}
	}
	if got := len(memory.ListSignals("node-1")); got != workers {
		t.Errorf("信号丢失: want %d, got %d", workers, got)
	}
	latest, ok := memory.LatestSignal("node-1")
	if !ok {
		t.Fatal("缺少最近信号")
	}
	if want := now.Add(time.Duration(workers) * time.Second); !latest.RecordedAt.Equal(want) {
		t.Errorf("最近信号时间不一致: want %v, got %v", want, latest.RecordedAt)
	}
}
