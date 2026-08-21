package aggregation

import (
	"example.com/trailbeacon/internal/domain"
	"time"
)

type HealthStats struct {
	Total       int `json:"total"`
	Active      int `json:"active"`
	Stale       int `json:"stale"`
	Silenced    int `json:"silenced"`
	Maintenance int `json:"maintenance"`
	Normal      int `json:"normal"`
	Attention   int `json:"attention"`
	Critical    int `json:"critical"`
}

func Summarize(items []domain.Beacon, now time.Time) HealthStats {
	result := HealthStats{Total: len(items)}
	for _, item := range items {
		status := item.EffectiveStatus(now, DefaultStaleAfter)
		risk := item.EffectiveRisk(now, DefaultStaleAfter)
		switch status {
		case domain.StatusActive:
			result.Active++
		case domain.StatusStale:
			result.Stale++
		case domain.StatusSilenced:
			result.Silenced++
		case domain.StatusMaintenance:
			result.Maintenance++
		}
		switch risk {
		case domain.RiskNormal:
			result.Normal++
		case domain.RiskAttention:
			result.Attention++
		case domain.RiskCritical:
			result.Critical++
		}
	}
	return result
}
func Healthy(stats HealthStats) bool { return stats.Critical == 0 && stats.Stale == 0 }
func Availability(stats HealthStats) float64 {
	if stats.Total == 0 {
		return 1
	}
	return float64(stats.Total-stats.Stale) / float64(stats.Total)
}
func RiskScore(beacon domain.Beacon, now time.Time) int {
	switch Classify(beacon, now) {
	case domain.RiskCritical:
		return 100
	case domain.RiskAttention:
		return 50
	default:
		return 0
	}
}
func MostUrgent(items []domain.Beacon, now time.Time) (domain.Beacon, bool) {
	if len(items) == 0 {
		return domain.Beacon{}, false
	}
	best := items[0]
	for _, item := range items[1:] {
		if RiskScore(item, now) > RiskScore(best, now) {
			best = item
		}
	}
	return best, true
}

func (s HealthStats) RiskCount() int {
	return s.Attention + s.Critical
}

func (s HealthStats) StatusCount() int {
	return s.Active + s.Stale + s.Silenced + s.Maintenance
}

func (s HealthStats) Percentage(value int) float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(value) * 100 / float64(s.Total)
}

func (s HealthStats) CriticalPercentage() float64 {
	return s.Percentage(s.Critical)
}

func (s HealthStats) AttentionPercentage() float64 {
	return s.Percentage(s.Attention)
}

func (s HealthStats) NormalPercentage() float64 {
	return s.Percentage(s.Normal)
}

func (s HealthStats) StalePercentage() float64 {
	return s.Percentage(s.Stale)
}

func (s HealthStats) ActivePercentage() float64 {
	return s.Percentage(s.Active)
}

func (s HealthStats) NeedsAttention() bool {
	return s.Attention > 0 || s.Critical > 0 || s.Stale > 0
}

func (s HealthStats) Severity() domain.RiskLevel {
	if s.Critical > 0 || s.Stale > 0 {
		return domain.RiskCritical
	}
	if s.Attention > 0 {
		return domain.RiskAttention
	}
	return domain.RiskNormal
}

func (s HealthStats) Merge(other HealthStats) HealthStats {
	return HealthStats{
		Total:       s.Total + other.Total,
		Active:      s.Active + other.Active,
		Stale:       s.Stale + other.Stale,
		Silenced:    s.Silenced + other.Silenced,
		Maintenance: s.Maintenance + other.Maintenance,
		Normal:      s.Normal + other.Normal,
		Attention:   s.Attention + other.Attention,
		Critical:    s.Critical + other.Critical,
	}
}

func (s HealthStats) IsConsistent() bool {
	return s.StatusCount() == s.Total && s.Normal+s.Attention+s.Critical == s.Total
}

func (s HealthStats) Zero() bool {
	return s.Total == 0
}

func (s HealthStats) WithTotal(total int) HealthStats {
	s.Total = total
	return s
}

func (s HealthStats) SummaryValues() []int {
	return []int{s.Total, s.Active, s.Stale, s.Silenced, s.Maintenance, s.Normal, s.Attention, s.Critical}
}

func (s HealthStats) StatusValues() []int {
	return []int{s.Active, s.Stale, s.Silenced, s.Maintenance}
}

func (s HealthStats) RiskValues() []int {
	return []int{s.Normal, s.Attention, s.Critical}
}

func (s HealthStats) AddStatus(status domain.BeaconStatus) HealthStats {
	s.Total++
	switch status {
	case domain.StatusActive:
		s.Active++
	case domain.StatusStale:
		s.Stale++
	case domain.StatusSilenced:
		s.Silenced++
	case domain.StatusMaintenance:
		s.Maintenance++
	}
	return s
}

func (s HealthStats) AddRisk(risk domain.RiskLevel) HealthStats {
	switch risk {
	case domain.RiskNormal:
		s.Normal++
	case domain.RiskAttention:
		s.Attention++
	case domain.RiskCritical:
		s.Critical++
	}
	return s
}

func (s HealthStats) CountsMatch() bool {
	return s.StatusCount() == s.Total && s.RiskCount()+s.Normal == s.Total
}

func (s HealthStats) HasStatus(status domain.BeaconStatus) bool {
	switch status {
	case domain.StatusActive:
		return s.Active > 0
	case domain.StatusStale:
		return s.Stale > 0
	case domain.StatusSilenced:
		return s.Silenced > 0
	case domain.StatusMaintenance:
		return s.Maintenance > 0
	default:
		return false
	}
}
func (s HealthStats) Any() bool   { return s.Total > 0 }
func (s HealthStats) Empty() bool { return s.Total == 0 }
