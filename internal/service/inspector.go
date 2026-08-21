package service

import (
	"example.com/trailbeacon/internal/aggregation"
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"time"
)

type Inspector struct {
	Store *store.Memory
	Clock clock.Clock
}

func NewInspector(s *store.Memory, c clock.Clock) *Inspector { return &Inspector{Store: s, Clock: c} }
func (i *Inspector) RouteHealth(route string) aggregation.HealthStats {
	return aggregation.Summarize(i.Store.ListByRoute(route), i.Clock.Now())
}
func (i *Inspector) Urgent(route string) (domain.Beacon, bool) {
	return aggregation.MostUrgent(i.Store.ListByRoute(route), i.Clock.Now())
}
func (i *Inspector) SignalsToday(id string) []domain.Signal {
	now := i.Clock.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return domain.SignalWindow(i.Store.ListSignals(id), start, now.Add(time.Second))
}
func (i *Inspector) LastSeen(id string) (time.Time, bool) {
	b, ok := i.Store.GetBeacon(id)
	if !ok || b.LastSignalAt == nil {
		return time.Time{}, false
	}
	return *b.LastSignalAt, true
}
func (i *Inspector) IsOperational(id string) bool {
	b, ok := i.Store.GetBeacon(id)
	if !ok {
		return false
	}
	return b.EffectiveStatus(i.Clock.Now(), aggregation.DefaultStaleAfter) == domain.StatusActive
}
func (i *Inspector) ActiveRoutes() []string { return i.Store.SnapshotRoutes() }

func (i *Inspector) SignalHistory(id string) []domain.Signal {
	return i.Store.ArrivalSignals(id)
}
