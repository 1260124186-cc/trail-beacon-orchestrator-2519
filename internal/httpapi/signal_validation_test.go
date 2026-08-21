package httpapi

import (
	"bytes"
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/service"
	"example.com/trailbeacon/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExpiredSignalIsRejectedAtHTTPBoundary(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	server := NewServer(service.NewBeaconService(memory, fixed), service.NewSignalService(memory, fixed), service.NewRouteService(memory, fixed), service.NewMaintenanceService(memory, fixed))
	req := httptest.NewRequest(http.MethodPost, "/v1/beacons", bytes.NewBufferString(`{"id":"old-beacon","route":"north-loop","latitude":35.1,"longitude":139.1}`))
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d", rec.Code)
	}
	old := now.Add(-48 * time.Hour).Format(time.RFC3339)
	req = httptest.NewRequest(http.MethodPost, "/v1/beacons/old-beacon/signals", bytes.NewBufferString(`{"recorded_at":"`+old+`","battery":80,"temperature":20}`))
	rec = httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expired signal status = %d, body=%s", rec.Code, rec.Body.String())
	}
}

func TestCurrentSignalStillAcceptedAtHTTPBoundary(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	server := NewServer(service.NewBeaconService(memory, fixed), service.NewSignalService(memory, fixed), service.NewRouteService(memory, fixed), service.NewMaintenanceService(memory, fixed))
	req := httptest.NewRequest(http.MethodPost, "/v1/beacons", bytes.NewBufferString(`{"id":"current-beacon","route":"north-loop","latitude":35.1,"longitude":139.1}`))
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	body := `{"recorded_at":"` + now.Format(time.RFC3339) + `","battery":80,"temperature":20}`
	req = httptest.NewRequest(http.MethodPost, "/v1/beacons/current-beacon/signals", bytes.NewBufferString(body))
	rec = httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("current signal status=%d", rec.Code)
	}
}

// 过期信号被拒绝后，节点的最近信号时间、电量与风险不得被旧读数覆盖。
func TestExpiredSignalDoesNotPoisonNodeState(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	server := NewServer(service.NewBeaconService(memory, fixed), service.NewSignalService(memory, fixed), service.NewRouteService(memory, fixed), service.NewMaintenanceService(memory, fixed))

	// 登记节点，电量 15% 让风险升至 attention。
	req := httptest.NewRequest(http.MethodPost, "/v1/beacons", bytes.NewBufferString(`{"id":"stale-node","route":"north-loop","latitude":35.1,"longitude":139.1}`))
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d", rec.Code)
	}

	// 当前信号正常接收，节点状态被更新。
	current := `{"recorded_at":"` + now.Format(time.RFC3339) + `","battery":15,"temperature":20}`
	req = httptest.NewRequest(http.MethodPost, "/v1/beacons/stale-node/signals", bytes.NewBufferString(current))
	rec = httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("current signal status=%d", rec.Code)
	}

	// 补传一份 48 小时前的旧信号，电量伪造为 80% 试图把风险压回 normal。
	old := now.Add(-48 * time.Hour).Format(time.RFC3339)
	stale := `{"recorded_at":"` + old + `","battery":80,"temperature":20}`
	req = httptest.NewRequest(http.MethodPost, "/v1/beacons/stale-node/signals", bytes.NewBufferString(stale))
	rec = httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expired signal status = %d, body=%s", rec.Code, rec.Body.String())
	}

	// 快照应仍反映当前信号：时间未被回拨、风险仍为 attention。
	req = httptest.NewRequest(http.MethodGet, "/v1/routes/north-loop/snapshot", nil)
	rec = httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("snapshot status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"last_signal_at":"`+now.Format(time.RFC3339)+`"`) {
		t.Fatalf("node time poisoned by stale signal: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"last_battery":15`) {
		t.Fatalf("node battery poisoned by stale signal: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"risk":"attention"`) {
		t.Fatalf("node risk poisoned by stale signal: %s", rec.Body.String())
	}
}
