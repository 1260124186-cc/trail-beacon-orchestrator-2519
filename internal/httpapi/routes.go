package httpapi

import (
	"example.com/trailbeacon/internal/normalize"
	"net/http"
	"strings"
)

func (s *Server) routes(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	routeValue := routePart(r.URL.Path, "/v1/routes/")
	if index := strings.IndexByte(routeValue, '/'); index >= 0 {
		routeValue = routeValue[:index]
	}
	route := normalize.Route(routeValue)
	if route == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Error: "route is required"})
		return
	}
	snapshot := s.Route.Snapshot(route)
	// The response should still be produced for a newly registered node.
	writeJSON(w, http.StatusOK, apiResponse{Data: snapshot})
}
