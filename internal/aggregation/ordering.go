package aggregation

import (
	"example.com/trailbeacon/internal/domain"
	"sort"
	"time"
)

func ByUrgency(items []domain.Beacon, now time.Time) []domain.Beacon {
	result := append([]domain.Beacon(nil), items...)
	sort.SliceStable(result, func(i, j int) bool {
		left, right := RiskScore(result[i], now), RiskScore(result[j], now)
		if left == right {
			return result[i].Age(now) > result[j].Age(now)
		}
		return left > right
	})
	return result
}
func ByNewestSignal(items []domain.Beacon) []domain.Beacon {
	result := append([]domain.Beacon(nil), items...)
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].LastSignalAt == nil {
			return false
		}
		if result[j].LastSignalAt == nil {
			return true
		}
		return result[i].LastSignalAt.After(*result[j].LastSignalAt)
	})
	return result
}
func GroupByRoute(items []domain.Beacon) map[string][]domain.Beacon {
	result := make(map[string][]domain.Beacon)
	for _, item := range items {
		result[item.Route] = append(result[item.Route], item)
	}
	return result
}
func RoutesWithRisk(items []domain.Beacon, now time.Time) []string {
	groups := GroupByRoute(items)
	result := make([]string, 0)
	for route, nodes := range groups {
		stats := Summarize(nodes, now)
		if stats.Critical > 0 || stats.Attention > 0 {
			result = append(result, route)
		}
	}
	sort.Strings(result)
	return result
}
func CopyAndRefresh(items []domain.Beacon, now time.Time) []domain.Beacon {
	result := make([]domain.Beacon, 0, len(items))
	for _, item := range items {
		result = append(result, Refresh(item, now))
	}
	return result
}
