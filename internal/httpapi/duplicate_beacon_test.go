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

func TestDuplicateBeaconRegistrationReturnsConflict(t *testing.T) {
	memory := store.NewMemory()
	fixed := clock.NewFixed(time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC))
	server := NewServer(service.NewBeaconService(memory, fixed), service.NewSignalService(memory, fixed), service.NewRouteService(memory, fixed), service.NewMaintenanceService(memory, fixed))
	payload := []byte(`{"id":"duplicate-beacon","route":"north-loop","latitude":35.1,"longitude":139.1}`)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/v1/beacons", bytes.NewReader(payload))
		rec := httptest.NewRecorder()
		server.Handler().ServeHTTP(rec, req)
		if i == 0 && rec.Code != http.StatusCreated {
			t.Fatalf("first status=%d", rec.Code)
		}
		if i == 1 && rec.Code != http.StatusConflict {
			t.Fatalf("duplicate status=%d body=%s", rec.Code, rec.Body.String())
		}
	}
}

func TestDistinctBeaconRegistrationStillWorks(t *testing.T) {
	memory := store.NewMemory()
	fixed := clock.NewFixed(time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC))
	server := NewServer(service.NewBeaconService(memory, fixed), service.NewSignalService(memory, fixed), service.NewRouteService(memory, fixed), service.NewMaintenanceService(memory, fixed))
	req := httptest.NewRequest(http.MethodPost, "/v1/beacons", bytes.NewBufferString(`{"id":"distinct-beacon","route":"north-loop","latitude":35.1,"longitude":139.1}`))
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d", rec.Code)
	}
}
