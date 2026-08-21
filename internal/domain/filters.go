package domain

import "time"

type BeaconFilter struct {
	Route          string
	Status         BeaconStatus
	Risk           RiskLevel
	MinimumBattery int
	Since          *time.Time
}

func (f BeaconFilter) Matches(beacon Beacon, now time.Time) bool {
	if f.Route != "" && beacon.Route != f.Route {
		return false
	}
	if f.Status != "" && beacon.EffectiveStatus(now, 15*time.Minute) != f.Status {
		return false
	}
	if f.Risk != "" && beacon.EffectiveRisk(now, 15*time.Minute) != f.Risk {
		return false
	}
	if f.MinimumBattery > 0 && beacon.LastBattery < f.MinimumBattery {
		return false
	}
	if f.Since != nil && (beacon.LastSignalAt == nil || beacon.LastSignalAt.Before(*f.Since)) {
		return false
	}
	return true
}

func FilterBeacons(items []Beacon, filter BeaconFilter, now time.Time) []Beacon {
	result := make([]Beacon, 0, len(items))
	for _, item := range items {
		if filter.Matches(item, now) {
			result = append(result, CloneBeacon(item))
		}
	}
	return result
}

func CountByStatus(items []Beacon, now time.Time) map[BeaconStatus]int {
	counts := make(map[BeaconStatus]int)
	for _, item := range items {
		counts[item.EffectiveStatus(now, 15*time.Minute)]++
	}
	return counts
}

func CountByRisk(items []Beacon, now time.Time) map[RiskLevel]int {
	counts := make(map[RiskLevel]int)
	for _, item := range items {
		counts[item.EffectiveRisk(now, 15*time.Minute)]++
	}
	return counts
}

func StatusSequence() []BeaconStatus {
	return []BeaconStatus{StatusActive, StatusStale, StatusSilenced, StatusMaintenance}
}
func RiskSequence() []RiskLevel { return []RiskLevel{RiskNormal, RiskAttention, RiskCritical} }

func (f BeaconFilter) Describe() map[string]any {
	result := make(map[string]any)
	result["route"] = f.Route
	result["status"] = f.Status
	result["risk"] = f.Risk
	result["minimum_battery"] = f.MinimumBattery
	if f.Since != nil {
		result["since"] = f.Since.UTC().Format(time.RFC3339)
	}
	return result
}

func (f BeaconFilter) Empty() bool {
	return f.Route == "" && f.Status == "" && f.Risk == "" && f.MinimumBattery == 0 && f.Since == nil
}
