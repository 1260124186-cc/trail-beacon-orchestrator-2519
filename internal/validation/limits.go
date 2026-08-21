package validation

import (
	"example.com/trailbeacon/internal/domain"
	"fmt"
)

func CheckTemperature(value float64) error {
	if value < -60 || value > 80 {
		return fmt.Errorf("%w: temperature", domain.ErrInvalidSignal)
	}
	return nil
}
func CheckBattery(value int) error {
	if value < 0 || value > 100 {
		return fmt.Errorf("%w: battery", domain.ErrInvalidSignal)
	}
	return nil
}
func CheckRouteLength(value string) error {
	if len([]rune(value)) > 80 {
		return domain.ErrInvalidBeacon
	}
	return nil
}
func CheckOperatorLength(value string) error {
	if len([]rune(value)) > 80 {
		return domain.ErrInvalidMaintenance
	}
	return nil
}
func CheckIdentifierCharacters(value string) error {
	for _, r := range value {
		if r < 'a' || r > 'z' {
			if r < '0' || r > '9' {
				if r != '-' && r != '_' {
					return domain.ErrInvalidBeacon
				}
			}
		}
	}
	return nil
}
func ValidateSignalValues(battery int, temperature float64) error {
	if err := CheckBattery(battery); err != nil {
		return err
	}
	return CheckTemperature(temperature)
}
func ValidateAllBeaconFields(id, route string, lat, lon float64) error {
	if id == "" || route == "" {
		return domain.ErrInvalidBeacon
	}
	if err := CheckIdentifierCharacters(id); err != nil {
		return err
	}
	if err := CheckRouteLength(route); err != nil {
		return err
	}
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return domain.ErrInvalidBeacon
	}
	return nil
}
