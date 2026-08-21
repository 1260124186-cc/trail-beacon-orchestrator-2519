package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/normalize"
	"example.com/trailbeacon/internal/store"
	"example.com/trailbeacon/internal/validation"
	"fmt"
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
		return domain.Beacon{}, fmt.Errorf("register beacon: %w", err)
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
	tx, err := s.Store.BeginBeaconUpdate(id)
	if err != nil {
		return domain.Beacon{}, err
	}
	b := tx.Beacon()
	until := s.Clock.Now().Add(duration)
	b.Status = domain.StatusSilenced
	b.SilenceUntil = &until
	b.Version++
	tx.SetBeacon(b)
	if err := tx.Commit(); err != nil {
		return domain.Beacon{}, err
	}
	return b, nil
}
