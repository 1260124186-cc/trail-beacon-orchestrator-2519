package runtime

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/config"
	"example.com/trailbeacon/internal/httpapi"
	"example.com/trailbeacon/internal/service"
	"example.com/trailbeacon/internal/store"
	"net/http"
	"time"
)

func BuildServer(cfg config.Config) *http.Server {
	memory := store.NewMemory()
	now := clock.SystemClock{}
	api := httpapi.NewServer(service.NewBeaconService(memory, now), service.NewSignalService(memory, now), service.NewRouteService(memory, now), service.NewMaintenanceService(memory, now))
	return &http.Server{Addr: cfg.Address, Handler: api.Handler(), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
}
