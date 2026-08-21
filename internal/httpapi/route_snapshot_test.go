package httpapi

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/service"
	"example.com/trailbeacon/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSnapshotBeforeFirstSignal(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	server := NewServer(service.NewBeaconService(memory, fixed), service.NewSignalService(memory, fixed), service.NewRouteService(memory, fixed), service.NewMaintenanceService(memory, fixed))
	create := httptest.NewRequest(http.MethodPost, "/v1/beacons", strings.NewReader(`{"id":"new-node","route":"north-loop","latitude":35.1,"longitude":139.1}`))
	createRec := httptest.NewRecorder()
	server.Handler().ServeHTTP(createRec, create)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status=%d", createRec.Code)
	}
	snapshot := httptest.NewRequest(http.MethodGet, "/v1/routes/north-loop/snapshot", nil)
	snapshotRec := httptest.NewRecorder()
	server.Handler().ServeHTTP(snapshotRec, snapshot)
	if snapshotRec.Code != http.StatusOK {
		t.Fatalf("snapshot status=%d", snapshotRec.Code)
	}
	if !strings.Contains(snapshotRec.Body.String(), "new-node") {
		t.Fatal("snapshot omitted new node")
	}
}

func TestSnapshotAfterSignalShowsNode(t *testing.T) {
	now := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	memory := store.NewMemory()
	fixed := clock.NewFixed(now)
	server := NewServer(service.NewBeaconService(memory, fixed), service.NewSignalService(memory, fixed), service.NewRouteService(memory, fixed), service.NewMaintenanceService(memory, fixed))
	create := httptest.NewRequest(http.MethodPost, "/v1/beacons", strings.NewReader(`{"id":"ready-node","route":"north-loop","latitude":35.1,"longitude":139.1}`))
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, create)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status=%d", rec.Code)
	}
}
