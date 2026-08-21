package domain

import "time"

func (b Beacon) IsSilent(now time.Time) bool {
	return b.Status == StatusSilenced && b.SilenceUntil != nil && now.Before(*b.SilenceUntil)
}
func (b Beacon) EffectiveStatus(now time.Time, staleAfter time.Duration) BeaconStatus {
	if b.Status == StatusMaintenance {
		return StatusMaintenance
	}
	if b.IsSilent(now) {
		return StatusSilenced
	}
	if b.LastSignalAt == nil || now.Sub(*b.LastSignalAt) > staleAfter {
		return StatusStale
	}
	return StatusActive
}
func (b Beacon) EffectiveRisk(now time.Time, staleAfter time.Duration) RiskLevel {
	status := b.EffectiveStatus(now, staleAfter)
	if status == StatusStale {
		return RiskCritical
	}
	if b.LastBattery > 0 && b.LastBattery < 20 {
		return RiskAttention
	}
	return RiskNormal
}
func NewBeacon(id, route string, lat, lon float64, now time.Time) Beacon {
	return Beacon{ID: id, Route: route, Latitude: lat, Longitude: lon, Status: StatusActive, Risk: RiskNormal, CreatedAt: now, Version: 1}
}
func (b *Beacon) ApplySignal(signal Signal) {
	// Current readings are replaced by every accepted signal.
	b.LastSignalAt = &signal.RecordedAt
	b.LastBattery = signal.Battery
	b.LastTemperature = signal.Temperature
	b.Status = StatusActive
	b.Version++
}
func (b *Beacon) ApplyMaintenance(note MaintenanceNote) {
	b.MaintenanceNote = &note
	b.Status = StatusMaintenance
	b.Version++
}
