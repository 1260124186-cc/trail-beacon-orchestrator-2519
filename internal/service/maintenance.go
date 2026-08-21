package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/normalize"
	"example.com/trailbeacon/internal/store"
	"example.com/trailbeacon/internal/validation"
)

type MaintenanceService struct {
	Store *store.Memory
	Clock clock.Clock
}

func NewMaintenanceService(s *store.Memory, c clock.Clock) *MaintenanceService {
	return &MaintenanceService{Store: s, Clock: c}
}
func (s *MaintenanceService) Record(id, note, operator string) (domain.Beacon, error) {
	if err := validation.MaintenanceInput(note, operator); err != nil {
		return domain.Beacon{}, err
	}
	recordedAt := s.Clock.Now()
	beacon, ok := s.Store.UpdateBeacon(normalize.Identifier(id), func(b *domain.Beacon) bool {
		b.ApplyMaintenance(domain.MaintenanceNote{Note: normalize.Note(note), Operator: normalize.Operator(operator), RecordedAt: recordedAt})
		return true
	})
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	return beacon, nil
}
func (s *MaintenanceService) Clear(id string) (domain.Beacon, error) {
	beacon, ok := s.Store.UpdateBeacon(id, func(b *domain.Beacon) bool {
		b.Status = domain.StatusActive
		b.MaintenanceNote = nil
		b.Version++
		return true
	})
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	return beacon, nil
}
