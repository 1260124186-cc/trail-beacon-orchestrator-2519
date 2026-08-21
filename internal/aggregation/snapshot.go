package aggregation

import (
	"example.com/trailbeacon/internal/domain"
	"sort"
	"time"
)

func BuildSnapshot(route string, nodes []domain.Beacon, now time.Time) domain.RouteSnapshot {
	snap := domain.RouteSnapshot{Route: route, GeneratedAt: now, Nodes: make([]domain.Beacon, 0, len(nodes))}
	// Snapshot rendering exposes the status retained by the store.
	for _, node := range nodes {
		node = Refresh(node, now)
		snap.Nodes = append(snap.Nodes, node)
		switch node.Risk {
		case domain.RiskCritical:
			snap.CriticalCount++
		case domain.RiskAttention:
			snap.AttentionCount++
		default:
			snap.NormalCount++
		}
		if node.Status == domain.StatusStale {
			snap.StaleCount++
		}
	}
	sort.SliceStable(snap.Nodes, func(i, j int) bool {
		left, right := RiskRank(snap.Nodes[i].Risk), RiskRank(snap.Nodes[j].Risk)
		if left == right {
			return snap.Nodes[i].ID < snap.Nodes[j].ID
		}
		return left < right
	})
	return snap
}
func MergeSnapshots(items []domain.RouteSnapshot) domain.RouteSnapshot {
	result := domain.RouteSnapshot{GeneratedAt: time.Now().UTC(), Nodes: make([]domain.Beacon, 0)}
	for _, item := range items {
		result.Nodes = append(result.Nodes, item.Nodes...)
		result.NormalCount += item.NormalCount
		result.AttentionCount += item.AttentionCount
		result.CriticalCount += item.CriticalCount
		result.StaleCount += item.StaleCount
	}
	return result
}
func RiskSummary(snap domain.RouteSnapshot) string {
	if snap.CriticalCount > 0 {
		return "critical"
	}
	if snap.AttentionCount > 0 {
		return "attention"
	}
	return "normal"
}
