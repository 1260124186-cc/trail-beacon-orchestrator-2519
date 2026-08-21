package httpapi

import (
	"example.com/trailbeacon/internal/domain"
	"net/http"
)

func (s *Server) beacons(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req beaconRequest
	if err := decode(r, &req); err != nil {
		writeError(w, domain.ErrInvalidBeacon)
		return
	}
	beacon, err := s.Beacon.Register(req.ID, req.Route, req.Latitude, req.Longitude)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, apiResponse{Data: beacon})
}
