package httpapi

import (
	"example.com/trailbeacon/internal/service"
	"net/http"
	"strings"
)

type Server struct {
	Beacon      *service.BeaconService
	Signal      *service.SignalService
	Route       *service.RouteService
	Maintenance *service.MaintenanceService
}

func NewServer(b *service.BeaconService, s *service.SignalService, r *service.RouteService, m *service.MaintenanceService) *Server {
	return &Server{Beacon: b, Signal: s, Route: r, Maintenance: m}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/v1/info", s.info)
	mux.HandleFunc("/v1/beacons", s.beacons)
	mux.HandleFunc("/v1/routes/", s.routes)
	mux.HandleFunc("/v1/beacons/", s.beaconActions)
	return logging(mux)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"service": "trail-beacon", "version": "1.0"})
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) })
}
func splitPath(path string) []string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
