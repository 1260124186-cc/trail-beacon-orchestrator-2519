package domain

import "errors"

var (
	ErrBeaconExists       = errors.New("beacon already exists")
	ErrBeaconNotFound     = errors.New("beacon not found")
	ErrRouteNotFound      = errors.New("route not found")
	ErrInvalidBeacon      = errors.New("invalid beacon")
	ErrInvalidSignal      = errors.New("invalid signal")
	ErrInvalidMaintenance = errors.New("invalid maintenance note")
	ErrSignalTooOld       = errors.New("signal is too old")
	ErrBeaconSilenced     = errors.New("beacon is silenced")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string { return e.Field + ": " + e.Message }

type ConflictError struct {
	Resource string
	ID       string
}

func (e ConflictError) Error() string { return e.Resource + " conflict: " + e.ID }

func IsNotFound(err error) bool {
	return errors.Is(err, ErrBeaconNotFound) || errors.Is(err, ErrRouteNotFound)
}

func IsSignalError(err error) bool {
	return errors.Is(err, ErrInvalidSignal) || errors.Is(err, ErrSignalTooOld)
}

func IsClientError(err error) bool {
	return errors.Is(err, ErrInvalidBeacon) || errors.Is(err, ErrInvalidSignal) || errors.Is(err, ErrInvalidMaintenance) || errors.Is(err, ErrSignalTooOld) || errors.Is(err, ErrBeaconSilenced)
}
