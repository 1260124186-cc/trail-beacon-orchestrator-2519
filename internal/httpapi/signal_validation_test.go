package httpapi

import (
	"bytes"
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/service"
	"example.com/trailbeacon/internal/store"
	"net/http"
	"net/http/httptest"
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
