package httpapi

import "time"

type beaconRequest struct {
	ID        string  `json:"id"`
	Route     string  `json:"route"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
type signalRequest struct {
	RecordedAt  time.Time `json:"recorded_at"`
	Battery     int       `json:"battery"`
	Temperature float64   `json:"temperature"`
}
type maintenanceRequest struct {
	Note     string `json:"note"`
	Operator string `json:"operator"`
}
type apiResponse struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}
