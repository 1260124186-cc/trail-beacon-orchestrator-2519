package httpapi

import (
	"example.com/trailbeacon/internal/aggregation"
	"net/http"
	"strings"
)

func (s *Server) queryBeacon(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(r.URL.Path)
	if len(parts) != 3 {
		http.NotFound(w, r)
		return
	}
	beacon, err := s.Beacon.Find(parts[2])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Data: beacon})
}
func (s *Server) queryRoutes(w http.ResponseWriter, r *http.Request) {
	routes := s.Route.Routes()
	writeJSON(w, http.StatusOK, apiResponse{Data: routes})
}
func (s *Server) diagnostic(w http.ResponseWriter, r *http.Request) {
	route := strings.TrimSpace(r.URL.Query().Get("route"))
	snapshot := s.Route.Snapshot(route)
	health := aggregation.Summarize(snapshot.Nodes, snapshot.GeneratedAt)
	writeJSON(w, http.StatusOK, apiResponse{Data: map[string]any{"snapshot": snapshot, "health": health}})
}
func (s *Server) writeMethodError(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Error: "method not allowed"})
}
func (s *Server) writeAccepted(w http.ResponseWriter, value any) {
	writeJSON(w, http.StatusAccepted, apiResponse{Data: value})
}
func (s *Server) writeCreated(w http.ResponseWriter, value any) {
	writeJSON(w, http.StatusCreated, apiResponse{Data: value})
}
