package httpapi

import (
	"example.com/trailbeacon/internal/domain"
	"net/http"
)

func (s *Server) beaconActions(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(r.URL.Path)
	if len(parts) < 3 || parts[0] != "v1" || parts[1] != "beacons" {
		http.NotFound(w, r)
		return
	}
	id := parts[2]
	if len(parts) == 4 && parts[3] == "signals" {
		s.signals(w, r, id)
		return
	}
	if len(parts) == 4 && parts[3] == "maintenance" {
		s.maintenance(w, r, id)
		return
	}
	writeError(w, domain.ErrBeaconNotFound)
}
func (s *Server) signals(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req signalRequest
	if err := decode(r, &req); err != nil {
		writeError(w, domain.ErrInvalidSignal)
		return
	}
	beacon, err := s.Signal.IngestContext(r.Context(), id, domain.Signal{RecordedAt: req.RecordedAt, Battery: req.Battery, Temperature: req.Temperature})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, apiResponse{Data: map[string]any{"accepted": true, "beacon": beacon}})
}
func (s *Server) maintenance(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req maintenanceRequest
	if err := decode(r, &req); err != nil {
		writeError(w, domain.ErrInvalidMaintenance)
		return
	}
	beacon, err := s.Maintenance.Record(id, req.Note, req.Operator)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, apiResponse{Data: beacon})
}
