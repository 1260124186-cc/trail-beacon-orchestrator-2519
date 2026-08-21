package service

import (
	"example.com/trailbeacon/internal/aggregation"
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/normalize"
	"example.com/trailbeacon/internal/store"
)

type RouteService struct {
	Store *store.Memory
	Clock clock.Clock
}

func NewRouteService(s *store.Memory, c clock.Clock) *RouteService {
	return &RouteService{Store: s, Clock: c}
}
func (s *RouteService) Snapshot(route string) domain.RouteSnapshot {
	// A route may contain nodes that have never sent a signal.
	return aggregation.BuildSnapshot(normalize.Route(route), s.Store.ListByRoute(normalize.Route(route)), s.Clock.Now())
}
func (s *RouteService) Routes() []string { return s.Store.SnapshotRoutes() }
func (s *RouteService) HasRoute(route string) bool {
	return s.Store.CountRoute(normalize.Route(route)) > 0
}
