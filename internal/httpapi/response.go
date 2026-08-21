package httpapi

import (
	"encoding/json"
	"errors"
	"example.com/trailbeacon/internal/domain"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if errors.Is(err, domain.ErrBeaconNotFound) {
		status = http.StatusNotFound
	}
	if errors.Is(err, domain.ErrBeaconExists) {
		status = http.StatusConflict
	}
	if errors.Is(err, domain.ErrRequestCanceled) {
		status = http.StatusRequestTimeout
	}
	writeJSON(w, status, apiResponse{Error: err.Error()})
}
func decode(r *http.Request, target any) error { return json.NewDecoder(r.Body).Decode(target) }
func routePart(path, prefix string) string {
	value := path[len(prefix):]
	for len(value) > 0 && value[0] == '/' {
		value = value[1:]
	}
	return value
}
