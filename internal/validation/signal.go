package validation

import (
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/normalize"
	"time"
)

const MaxSignalAge = 24 * time.Hour

func SignalInput(recorded time.Time, battery int, temperature float64, now time.Time) error {
	if recorded.IsZero() {
		return domain.ErrInvalidSignal
	}
	if battery < 0 || battery > 100 {
		return domain.ErrInvalidSignal
	}
	if temperature < -60 || temperature > 80 {
		return domain.ErrInvalidSignal
	}
	if recorded.After(now.Add(2 * time.Minute)) {
		return domain.ErrInvalidSignal
	}
	if recorded.Before(now.Add(-MaxSignalAge)) {
		return domain.ErrSignalTooOld
	}
	return nil
}
func NormalizeSignal(signal domain.Signal) domain.Signal {
	signal.Battery = normalize.Battery(signal.Battery)
	signal.Temperature = normalize.Temperature(signal.Temperature)
	signal.RecordedAt = signal.RecordedAt.UTC()
	return signal
}
func HealthForBattery(battery int) domain.RiskLevel {
	if battery < 10 {
		return domain.RiskCritical
	}
	if battery < 20 {
		return domain.RiskAttention
	}
	return domain.RiskNormal
}
