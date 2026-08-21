package validation

import (
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/normalize"
)

func BeaconInput(id, route string, lat, lon float64) (string, string, error) {
	id = normalize.Identifier(id)
	route = normalize.Route(route)
	if len(id) < 3 || len(id) > 64 {
		return id, route, domain.ValidationError{Field: "id", Message: "must be 3-64 characters"}
	}
	if normalize.IsBlank(route) {
		return id, route, domain.ValidationError{Field: "route", Message: "is required"}
	}
	if !normalize.InCoordinateRange(lat, lon) {
		return id, route, domain.ErrInvalidBeacon
	}
	return id, route, nil
}
func MaintenanceInput(note, operator string) error {
	if normalize.IsBlank(note) || normalize.IsBlank(operator) {
		return domain.ErrInvalidMaintenance
	}
	if len([]rune(note)) > 500 {
		return domain.ErrInvalidMaintenance
	}
	return nil
}
func RouteName(value string) error {
	if normalize.IsBlank(normalize.Route(value)) {
		return domain.ErrInvalidBeacon
	}
	return nil
}
