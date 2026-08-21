package httpapi

import (
	"errors"
	"example.com/trailbeacon/internal/domain"
	"net/http"
)

type ErrorMapper struct{}

func (ErrorMapper) Status(err error) int {
	switch {
	case errors.Is(err, domain.ErrBeaconNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrBeaconExists):
		return http.StatusConflict
	case errors.Is(err, domain.ErrInvalidBeacon):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidSignal):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidMaintenance):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrRequestCanceled):
		return http.StatusRequestTimeout
	default:
		return http.StatusInternalServerError
	}
}
func (m ErrorMapper) Response(err error) apiResponse { return apiResponse{Error: err.Error()} }
func (m ErrorMapper) Write(w http.ResponseWriter, err error) {
	writeJSON(w, m.Status(err), m.Response(err))
}
func IsJSONRequest(r *http.Request) bool { return r.Header.Get("Content-Type") == "application/json" }
func RequestID(r *http.Request) string   { return r.Header.Get("X-Request-ID") }
