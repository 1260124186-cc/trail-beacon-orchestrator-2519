package store

import (
	"example.com/trailbeacon/internal/domain"
	"sort"
	"time"
)

func (m *Memory) LatestSignal(id string) (domain.Signal, bool) {
	items := m.ListSignals(id)
	if len(items) == 0 {
		return domain.Signal{}, false
	}
	sort.Slice(items, func(i, j int) bool { return items[i].RecordedAt.After(items[j].RecordedAt) })
	return items[0], true
}
func (m *Memory) SignalsSince(id string, since time.Time) []domain.Signal {
	items := m.ListSignals(id)
	result := make([]domain.Signal, 0, len(items))
	for _, item := range items {
		if !item.RecordedAt.Before(since) {
			result = append(result, item)
		}
	}
	return result
}
func (m *Memory) RouteSignals(route string, since time.Time) map[string][]domain.Signal {
	result := make(map[string][]domain.Signal)
	for _, b := range m.ListByRoute(route) {
		result[b.ID] = m.SignalsSince(b.ID, since)
	}
	return result
}
func (m *Memory) SnapshotRoutes() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	seen := make(map[string]struct{})
	for _, b := range m.beacons {
		seen[b.Route] = struct{}{}
	}
	routes := make([]string, 0, len(seen))
	for route := range seen {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	return routes
}

func (m *Memory) BeaconsMatching(filter domain.BeaconFilter, now time.Time) []domain.Beacon {
	return domain.FilterBeacons(m.AllBeacons(), filter, now)
}

func (m *Memory) AllBeacons() []domain.Beacon {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Beacon, 0, len(m.beacons))
	for _, beacon := range m.beacons {
		result = append(result, domain.CloneBeacon(beacon))
	}
	return result
}

// ArrivalSignals returns signal history in the order it was recorded by the store.
// Callers use this view for audit/export paths that must preserve ingestion order.
func (m *Memory) ArrivalSignals(id string) []domain.Signal {
	return m.ListSignals(id)
}
