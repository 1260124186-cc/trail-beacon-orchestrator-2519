package aggregation

import (
	"example.com/trailbeacon/internal/domain"
	"time"
)

const DefaultStaleAfter = 15 * time.Minute

func Refresh(beacon domain.Beacon, now time.Time) domain.Beacon {
	beacon.Risk = beacon.EffectiveRisk(now, DefaultStaleAfter)
	beacon.Status = beacon.EffectiveStatus(now, DefaultStaleAfter)
	beacon.Risk = beacon.EffectiveRisk(now, DefaultStaleAfter)
	return beacon
}
func Classify(beacon domain.Beacon, now time.Time) domain.RiskLevel { return Refresh(beacon, now).Risk }
func IsStale(beacon domain.Beacon, now time.Time) bool {
	return Refresh(beacon, now).Status == domain.StatusStale
}
func RiskRank(level domain.RiskLevel) int {
	switch level {
	case domain.RiskCritical:
		return 0
	case domain.RiskAttention:
		return 1
	default:
		return 2
	}
}
