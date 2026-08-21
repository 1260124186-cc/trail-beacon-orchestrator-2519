package service

import (
	"example.com/trailbeacon/internal/aggregation"
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"time"
)

type LifecycleService struct {
	Store *store.Memory
	Clock clock.Clock
}

func NewLifecycleService(s *store.Memory, c clock.Clock) *LifecycleService {
	return &LifecycleService{Store: s, Clock: c}
}
func (l *LifecycleService) RefreshAll() []domain.Beacon {
	items := make([]domain.Beacon, 0)
	for _, route := range l.Store.SnapshotRoutes() {
		for _, item := range l.Store.ListByRoute(route) {
			items = append(items, aggregation.Refresh(item, l.Clock.Now()))
		}
	}
	return items
}
func (l *LifecycleService) StaleIDs() []string {
	result := make([]string, 0)
	for _, item := range l.RefreshAll() {
		if item.Status == domain.StatusStale {
			result = append(result, item.ID)
		}
	}
	return result
}
func (l *LifecycleService) SilenceExpired(id string) bool {
	b, ok := l.Store.GetBeacon(id)
	if !ok || b.SilenceUntil == nil {
		return false
	}
	return !l.Clock.Now().Before(*b.SilenceUntil)
}
func (l *LifecycleService) NeedsVisit(id string) bool {
	b, ok := l.Store.GetBeacon(id)
	if !ok {
		return false
	}
	return aggregation.RiskScore(b, l.Clock.Now()) > 0
}
func (l *LifecycleService) NextReview(id string) time.Time {
	b, ok := l.Store.GetBeacon(id)
	if !ok || b.LastSignalAt == nil {
		return l.Clock.Now()
	}
	return b.LastSignalAt.Add(aggregation.DefaultStaleAfter)
}
