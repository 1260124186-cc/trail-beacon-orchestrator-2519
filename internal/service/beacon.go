package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/normalize"
	"example.com/trailbeacon/internal/store"
	"example.com/trailbeacon/internal/validation"
	"time"
)

type BeaconService struct {
	Store *store.Memory
	Clock clock.Clock
}

func NewBeaconService(s *store.Memory, c clock.Clock) *BeaconService {
	return &BeaconService{Store: s, Clock: c}
}
func (s *BeaconService) Register(id, route string, lat, lon float64) (domain.Beacon, error) {
	id, route, err := validation.BeaconInput(id, route, lat, lon)
	if err != nil {
		return domain.Beacon{}, err
	}
	beacon := domain.NewBeacon(id, route, normalize.Coordinate(lat), normalize.Coordinate(lon), s.Clock.Now())
	if err := s.Store.CreateBeacon(beacon); err != nil {
		return domain.Beacon{}, err
	}
	return beacon, nil
}
func (s *BeaconService) Find(id string) (domain.Beacon, error) {
	b, ok := s.Store.GetBeacon(normalize.Identifier(id))
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	return b, nil
}
func (s *BeaconService) CountRoute(route string) int {
	return s.Store.CountRoute(normalize.Route(route))
}
func (s *BeaconService) Silence(id string, duration time.Duration) (domain.Beacon, error) {
	until := s.Clock.Now().Add(duration)
	beacon, ok := s.Store.UpdateBeacon(id, func(b *domain.Beacon) bool {
		b.Status = domain.StatusSilenced
		b.SilenceUntil = &until
		b.Version++
		return true
	})
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	return beacon, nil
}
